# Con el provider simulado, apply no crea nada en AWS: solo inventa los ID para poder compararlos.
mock_provider "aws" {
  # El simulador inventa texto al azar como JSON de las políticas; el provider exige un JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  # El provider revisa que estos atributos sean ARN de verdad.
  mock_data "aws_caller_identity" {
    defaults = {
      account_id = "123456789012"
    }
  }

  # El tablero necesita saber en qué región dibuja las métricas.
  mock_data "aws_region" {
    defaults = {
      region = "sa-east-1"
    }
  }

  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_sns_topic" {
    defaults = {
      arn = "arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-alarmas"
    }
  }
}

variables {
  proyecto                    = "puriy-project"
  entorno                     = "dev"
  balanceador_arn             = "arn:aws:elasticloadbalancing:sa-east-1:123456789012:loadbalancer/app/puriy-project-dev-api/0123456789abcdef"
  ecs_cluster_name            = "puriy-project-dev"
  ecs_service_name            = "puriy-project-dev-api"
  ecs_service_trabajador_name = "puriy-project-dev-trabajador"
  grupo_logs_api_name         = "/puriy-project/dev/api"
  cola_comprobantes_arn       = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-emitir-comprobante"
  funciones = {
    redimensionar-foto = {
      lambda_function_name = "puriy-project-dev-redimensionar-foto"
      cola_errores_arn     = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-redimensionar-foto-errores"
    }
  }
}

run "el_tema_de_alarmas_es_normal_y_cifrado" {
  command = apply

  assert {
    condition     = aws_sns_topic.this.name == "puriy-project-dev-alarmas" && !aws_sns_topic.this.fifo_topic
    error_message = "El tema de alarmas debe ser normal y no FIFO: CloudWatch no puede avisar a un tema FIFO."
  }

  assert {
    condition     = aws_sns_topic.this.kms_master_key_id == aws_kms_key.this.arn && aws_kms_key.this.enable_key_rotation
    error_message = "El tema debe guardar los avisos cifrados con su propia llave, que rota sola."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.llave.statement :
      declaracion.actions == toset(["kms:Decrypt", "kms:GenerateDataKey*"])
      && anytrue([for principal in declaracion.principals : principal.identifiers == toset(["cloudwatch.amazonaws.com"])])
    ])
    error_message = "CloudWatch debe poder usar la llave, o sus alarmas no llegan al tema cifrado."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.llave.statement :
      anytrue([for principal in declaracion.principals : principal.identifiers == toset(["cloudwatch.amazonaws.com"])])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:SourceAccount" && condicion.values == tolist(["123456789012"])])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:SourceArn" && condicion.values == tolist(["arn:aws:cloudwatch:sa-east-1:123456789012:alarm:*"])])
    ])
    error_message = "CloudWatch solo debe usar la llave para las alarmas de esta cuenta, así otra cuenta no la usa a través del servicio."
  }

  assert {
    condition     = output.tema_alarmas_arn == aws_sns_topic.this.arn && output.llave_arn == aws_kms_key.this.arn
    error_message = "Las salidas deben dar el tema, para suscribirse a los avisos, y su llave."
  }
}

run "cada_senal_tiene_su_alarma" {
  command = apply

  assert {
    condition     = toset(keys(aws_cloudwatch_metric_alarm.balanceador)) == toset(["api-5xx", "balanceador-5xx", "api-latencia-p95"])
    error_message = "El balanceador debe vigilar los 5xx de la API, los suyos propios y el p95 del tiempo de respuesta."
  }

  assert {
    condition     = toset(keys(aws_cloudwatch_metric_alarm.servicios)) == toset(["api-cpu", "api-memoria", "api-sin-tareas", "trabajador-cpu", "trabajador-memoria", "trabajador-sin-tareas"])
    error_message = "La API y el trabajador deben vigilar su CPU, su memoria y que tengan tareas corriendo."
  }

  assert {
    condition     = toset(keys(aws_cloudwatch_metric_alarm.funciones)) == toset(["redimensionar-foto-errores", "redimensionar-foto-limitada"]) && toset(keys(aws_cloudwatch_metric_alarm.colas_errores)) == toset(["redimensionar-foto"])
    error_message = "Cada Lambda debe vigilar sus errores, sus invocaciones limitadas y su cola de errores."
  }
}

run "todas_las_alarmas_avisan_al_tema" {
  command = apply

  assert {
    condition = alltrue([
      for alarma in concat(values(aws_cloudwatch_metric_alarm.balanceador), values(aws_cloudwatch_metric_alarm.servicios), values(aws_cloudwatch_metric_alarm.funciones), values(aws_cloudwatch_metric_alarm.colas_errores)) :
      alarma.actions_enabled && alarma.alarm_actions == toset([aws_sns_topic.this.arn]) && alarma.ok_actions == toset([aws_sns_topic.this.arn])
    ])
    error_message = "Cada alarma debe avisar al tema cuando salta y cuando vuelve a la normalidad."
  }

  assert {
    condition = alltrue([
      for alarma in concat(values(aws_cloudwatch_metric_alarm.balanceador), values(aws_cloudwatch_metric_alarm.servicios), values(aws_cloudwatch_metric_alarm.funciones), values(aws_cloudwatch_metric_alarm.colas_errores)) :
      startswith(alarma.alarm_name, "puriy-project-dev-")
    ])
    error_message = "Las alarmas deben llevar el prefijo del entorno, el único que el pipeline puede crear."
  }
}

run "el_balanceador_se_vigila_por_su_nombre_y_el_p95" {
  command = apply

  assert {
    condition     = alltrue([for alarma in aws_cloudwatch_metric_alarm.balanceador : alarma.dimensions["LoadBalancer"] == "app/puriy-project-dev-api/0123456789abcdef"])
    error_message = "CloudWatch identifica al balanceador por el final de su ARN, app/<nombre>/<id>."
  }

  assert {
    condition     = aws_cloudwatch_metric_alarm.balanceador["api-latencia-p95"].extended_statistic == "p95" && aws_cloudwatch_metric_alarm.balanceador["api-latencia-p95"].threshold == 2
    error_message = "La latencia debe avisar cuando el p95 llega a 2 segundos."
  }
}

run "un_servicio_sin_tareas_avisa_aunque_no_haya_datos" {
  command = apply

  assert {
    condition     = aws_cloudwatch_metric_alarm.servicios["trabajador-cpu"].dimensions["ClusterName"] == "puriy-project-dev" && aws_cloudwatch_metric_alarm.servicios["trabajador-cpu"].dimensions["ServiceName"] == "puriy-project-dev-trabajador"
    error_message = "Cada alarma de un servicio debe mirar ese servicio en su clúster."
  }

  assert {
    condition = alltrue([
      for clave in ["api-sin-tareas", "trabajador-sin-tareas"] :
      aws_cloudwatch_metric_alarm.servicios[clave].comparison_operator == "LessThanThreshold"
      && aws_cloudwatch_metric_alarm.servicios[clave].threshold == 1
      && aws_cloudwatch_metric_alarm.servicios[clave].treat_missing_data == "breaching"
    ])
    error_message = "Un servicio sin tareas no manda datos: la falta de datos debe contar como alarma."
  }
}

run "la_cola_de_errores_avisa_con_un_solo_mensaje" {
  command = apply

  assert {
    condition     = aws_cloudwatch_metric_alarm.colas_errores["redimensionar-foto"].dimensions["QueueName"] == "puriy-project-dev-redimensionar-foto-errores" && aws_cloudwatch_metric_alarm.colas_errores["redimensionar-foto"].threshold == 1
    error_message = "La cola de errores debe avisar desde el primer mensaje que queda sin procesar."
  }

  assert {
    condition     = aws_cloudwatch_metric_alarm.funciones["redimensionar-foto-errores"].dimensions["FunctionName"] == "puriy-project-dev-redimensionar-foto"
    error_message = "Las alarmas de una Lambda deben mirar esa Lambda."
  }
}

run "sin_funciones_no_hay_alarmas_de_lambda" {
  command = apply

  variables {
    funciones = {}
  }

  assert {
    condition     = length(aws_cloudwatch_metric_alarm.funciones) == 0 && length(aws_cloudwatch_metric_alarm.colas_errores) == 0
    error_message = "Sin Lambdas que vigilar no debe haber alarmas que pagar."
  }
}

run "rechaza_un_entorno_desconocido" {
  command = plan

  variables {
    entorno = "pruebas"
  }

  expect_failures = [var.entorno]
}

run "rechaza_un_balanceador_que_no_es_un_arn" {
  command = plan

  variables {
    balanceador_arn = "puriy-project-dev-api"
  }

  expect_failures = [var.balanceador_arn]
}


run "el_tablero_lleva_el_prefijo_del_entorno" {
  command = apply

  assert {
    condition     = aws_cloudwatch_dashboard.this.dashboard_name == "puriy-project-dev-operacion"
    error_message = "El tablero debe llevar el prefijo del entorno, el único que el pipeline puede crear."
  }

  assert {
    condition     = output.tablero_nombre == aws_cloudwatch_dashboard.this.dashboard_name
    error_message = "La salida debe dar el nombre del tablero para abrirlo en la consola."
  }
}

run "el_tablero_muestra_el_estado_de_todas_las_alarmas" {
  command = apply

  variables {
    conciliacion = {
      grupo_logs_name         = "/puriy-project/dev/lambda/conciliar-pagos"
      cola_errores_avisos_arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-avisos-pago-errores.fifo"
    }
  }

  assert {
    condition = toset(one([
      for widget in jsondecode(aws_cloudwatch_dashboard.this.dashboard_body).widgets : widget.properties.alarms if widget.type == "alarm"
      ])) == toset(concat(
      [for alarma in values(aws_cloudwatch_metric_alarm.balanceador) : alarma.arn],
      [for alarma in values(aws_cloudwatch_metric_alarm.servicios) : alarma.arn],
      [for alarma in values(aws_cloudwatch_metric_alarm.funciones) : alarma.arn],
      [for alarma in values(aws_cloudwatch_metric_alarm.colas_errores) : alarma.arn],
      [aws_cloudwatch_metric_alarm.pagos_en_revision.arn, aws_cloudwatch_metric_alarm.ventas_fallidas.arn, aws_cloudwatch_metric_alarm.devolucion_pendiente.arn, aws_cloudwatch_metric_alarm.comprobantes_atrasados.arn, aws_cloudwatch_metric_alarm.panel_lento.arn],
      aws_cloudwatch_metric_alarm.pagos_atrasados[*].arn,
      aws_cloudwatch_metric_alarm.avisos_con_errores[*].arn,
    ))
    error_message = "El tablero debe abrir con el estado de todas las alarmas, también las de las ventas, sin que falte ninguna."
  }
}

run "el_tablero_mira_al_balanceador_los_servicios_y_las_lambdas" {
  command = apply

  assert {
    condition     = strcontains(aws_cloudwatch_dashboard.this.dashboard_body, "\"LoadBalancer\",\"app/puriy-project-dev-api/0123456789abcdef\"")
    error_message = "Los gráficos del balanceador deben usar el final de su ARN, app/<nombre>/<id>."
  }

  assert {
    condition = alltrue([
      strcontains(aws_cloudwatch_dashboard.this.dashboard_body, "\"ClusterName\",\"puriy-project-dev\""),
      strcontains(aws_cloudwatch_dashboard.this.dashboard_body, "\"ServiceName\",\"puriy-project-dev-api\""),
      strcontains(aws_cloudwatch_dashboard.this.dashboard_body, "\"ServiceName\",\"puriy-project-dev-trabajador\""),
    ])
    error_message = "Los gráficos de ECS deben mirar la API y el trabajador en su clúster."
  }

  assert {
    condition = alltrue([
      strcontains(aws_cloudwatch_dashboard.this.dashboard_body, "\"FunctionName\",\"puriy-project-dev-redimensionar-foto\""),
      strcontains(aws_cloudwatch_dashboard.this.dashboard_body, "\"QueueName\",\"puriy-project-dev-redimensionar-foto-errores\""),
    ])
    error_message = "Cada Lambda debe mostrar sus métricas y las de su cola de errores."
  }
}

run "los_graficos_usan_la_region_y_caben_en_la_cuadricula" {
  command = apply

  assert {
    condition     = alltrue([for widget in jsondecode(aws_cloudwatch_dashboard.this.dashboard_body).widgets : widget.properties.region == "sa-east-1" if widget.type == "metric"])
    error_message = "Cada gráfico debe dibujar las métricas de la región donde corre el entorno."
  }

  assert {
    condition     = alltrue([for widget in jsondecode(aws_cloudwatch_dashboard.this.dashboard_body).widgets : widget.x >= 0 && widget.x + widget.width <= 24])
    error_message = "Ningún gráfico debe salirse de las 24 columnas del tablero."
  }
}

run "cada_lambda_agrega_su_fila_de_graficos" {
  command = apply

  assert {
    condition     = length(jsondecode(aws_cloudwatch_dashboard.this.dashboard_body).widgets) == 12
    error_message = "El tablero debe tener 8 gráficos fijos más 4 por cada Lambda."
  }
}

run "sin_funciones_el_tablero_no_tiene_graficos_de_lambda" {
  command = apply

  variables {
    funciones = {}
  }

  assert {
    condition     = length(jsondecode(aws_cloudwatch_dashboard.this.dashboard_body).widgets) == 8
    error_message = "Sin Lambdas, el tablero solo debe tener los 8 gráficos fijos."
  }

  assert {
    condition     = !strcontains(aws_cloudwatch_dashboard.this.dashboard_body, "AWS/Lambda") && !strcontains(aws_cloudwatch_dashboard.this.dashboard_body, "AWS/SQS")
    error_message = "Sin Lambdas no debe haber gráficos de Lambda ni de colas."
  }

  assert {
    condition     = length(one([for widget in jsondecode(aws_cloudwatch_dashboard.this.dashboard_body).widgets : widget.properties.alarms if widget.type == "alarm"])) == 14
    error_message = "Sin Lambdas, el tablero solo debe mostrar las 9 alarmas del balanceador y los servicios, las 4 de las ventas y la del panel."
  }
}

run "los_grupos_de_trazas_separan_errores_y_lentas" {
  command = apply

  assert {
    condition     = aws_xray_group.errores.group_name == "puriy-project-dev-errores" && aws_xray_group.errores.filter_expression == "fault = true OR error = true"
    error_message = "El grupo de errores debe reunir las trazas con fallos del servidor o del cliente."
  }

  assert {
    condition     = aws_xray_group.lentas.group_name == "puriy-project-dev-lentas" && aws_xray_group.lentas.filter_expression == "responsetime >= 2"
    error_message = "El grupo de lentas debe reunir las trazas que tardan 2 segundos o más, igual que la alarma del p95."
  }

  assert {
    condition = alltrue([
      for grupo in [aws_xray_group.errores, aws_xray_group.lentas] :
      one(grupo.insights_configuration).insights_enabled && one(grupo.insights_configuration).notifications_enabled
    ])
    error_message = "Cada grupo debe tener insights activados, con sus notificaciones, para detectar anomalías sin buscarlas."
  }
}

run "la_regla_de_muestreo_es_del_entorno_y_va_antes_que_la_de_x_ray" {
  command = apply

  assert {
    condition     = aws_xray_sampling_rule.this.rule_name == "puriy-project-dev-muestreo" && aws_xray_sampling_rule.this.priority == 1010
    error_message = "La regla debe llevar el prefijo del entorno y una prioridad propia, menor que la de X-Ray (10000)."
  }

  assert {
    condition     = aws_xray_sampling_rule.this.reservoir_size == 1 && aws_xray_sampling_rule.this.fixed_rate == 0.05
    error_message = "Debe trazar 1 pedido por segundo garantizado y el 5 % del resto."
  }

  assert {
    condition = alltrue([
      aws_xray_sampling_rule.this.service_name == "puriy-project-dev-*",
      aws_xray_sampling_rule.this.service_type == "*",
      aws_xray_sampling_rule.this.host == "*",
      aws_xray_sampling_rule.this.http_method == "*",
      aws_xray_sampling_rule.this.url_path == "*",
      aws_xray_sampling_rule.this.resource_arn == "*",
    ])
    error_message = "La regla solo debe valer para los servicios de su entorno, o la de dev afectaría a las trazas de prod."
  }
}

run "los_nombres_de_trazas_caben_en_32_caracteres" {
  command = apply

  variables {
    entorno = "local"
  }

  assert {
    condition = alltrue([
      for nombre in [aws_xray_group.errores.group_name, aws_xray_group.lentas.group_name, aws_xray_sampling_rule.this.rule_name] :
      length(nombre) <= 32
    ])
    error_message = "X-Ray no acepta nombres de más de 32 caracteres, ni con el entorno de nombre más largo."
  }

  assert {
    condition     = aws_xray_sampling_rule.this.priority == 1000
    error_message = "Cada entorno debe tener su propia prioridad: dos reglas de la cuenta no pueden compartirla."
  }
}

run "un_pago_en_revision_avisa_con_el_primero" {
  command = plan

  assert {
    condition     = aws_cloudwatch_log_metric_filter.pagos_en_revision.log_group_name == "/puriy-project/dev/api" && aws_cloudwatch_log_metric_filter.pagos_en_revision.pattern == "{ $.msg = \"pago en revisión\" }"
    error_message = "El filtro debe contar los mensajes «pago en revisión» del grupo de logs de la API."
  }

  assert {
    condition     = aws_cloudwatch_metric_alarm.pagos_en_revision.metric_name == "PagosEnRevision" && aws_cloudwatch_metric_alarm.pagos_en_revision.namespace == "puriy-project-dev/ventas" && aws_cloudwatch_metric_alarm.pagos_en_revision.threshold == 1 && aws_cloudwatch_metric_alarm.pagos_en_revision.treat_missing_data == "notBreaching"
    error_message = "Un solo pago en revisión en 5 minutos debe sonar, y sin pagos no hay nada que avisar."
  }
}

run "un_comprobante_atrasado_avisa_a_los_15_minutos" {
  command = plan

  assert {
    condition     = aws_cloudwatch_metric_alarm.comprobantes_atrasados.namespace == "AWS/SQS" && aws_cloudwatch_metric_alarm.comprobantes_atrasados.metric_name == "ApproximateAgeOfOldestMessage" && aws_cloudwatch_metric_alarm.comprobantes_atrasados.threshold == 900
    error_message = "La alarma debe sonar cuando el mensaje más viejo de la cola de comprobantes espera 15 minutos o más."
  }

  assert {
    condition     = aws_cloudwatch_metric_alarm.comprobantes_atrasados.dimensions["QueueName"] == "puriy-project-dev-emitir-comprobante" && aws_cloudwatch_metric_alarm.comprobantes_atrasados.treat_missing_data == "notBreaching"
    error_message = "La alarma mira la cola de comprobantes por su nombre, y una cola vacía no es una alarma."
  }
}
run "un_pago_sin_resolver_pasado_el_plazo_alerta_al_supervisor" {
  command = apply

  variables {
    conciliacion = {
      grupo_logs_name         = "/puriy-project/dev/lambda/conciliar-pagos"
      cola_errores_avisos_arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-avisos-pago-errores.fifo"
    }
  }

  assert {
    condition = alltrue([
      aws_cloudwatch_log_metric_filter.pagos_atrasados[0].log_group_name == "/puriy-project/dev/lambda/conciliar-pagos",
      strcontains(aws_cloudwatch_log_metric_filter.pagos_atrasados[0].pattern, "conciliación terminada"),
      aws_cloudwatch_log_metric_filter.pagos_atrasados[0].metric_transformation[0].value == "$.atrasados",
    ])
    error_message = "La métrica debe contar los pagos atrasados que registra cada conciliación."
  }

  assert {
    condition     = aws_cloudwatch_metric_alarm.pagos_atrasados[0].threshold == 1 && aws_cloudwatch_metric_alarm.pagos_atrasados[0].statistic == "Maximum" && aws_cloudwatch_metric_alarm.pagos_atrasados[0].alarm_actions == toset([aws_sns_topic.this.arn])
    error_message = "Un solo pago sin resolver pasado el plazo debe avisar al tema de alarmas."
  }

  assert {
    condition     = aws_cloudwatch_metric_alarm.avisos_con_errores[0].dimensions["QueueName"] == "puriy-project-dev-avisos-pago-errores.fifo" && aws_cloudwatch_metric_alarm.avisos_con_errores[0].threshold == 1
    error_message = "Un aviso de pago que agotó sus intentos debe avisar al tema de alarmas."
  }
}

run "sin_conciliacion_no_hay_alarmas_de_pagos_sin_resolver" {
  command = apply

  assert {
    condition     = length(aws_cloudwatch_metric_alarm.pagos_atrasados) == 0 && length(aws_cloudwatch_metric_alarm.avisos_con_errores) == 0
    error_message = "Sin la conciliación no hay nada que vigilar."
  }
}

run "el_modulo_dice_que_lambdas_vigila" {
  command = plan

  assert {
    condition     = length(output.funciones_vigiladas) == 1 && contains(output.funciones_vigiladas, "redimensionar-foto")
    error_message = "El módulo debe devolver la clave de cada Lambda que vigila, para que el entorno compruebe que ninguna quedó sin alarmas."
  }
}

run "una_devolucion_pendiente_se_cuenta_en_los_logs_de_la_api" {
  command = plan

  assert {
    condition     = aws_cloudwatch_log_metric_filter.devolucion_pendiente.log_group_name == "/puriy-project/dev/api" && aws_cloudwatch_log_metric_filter.devolucion_pendiente.pattern == "{ $.msg = \"devolución pendiente\" }"
    error_message = "El filtro debe contar los mensajes «devolución pendiente» del grupo de logs de la API."
  }

  assert {
    condition     = aws_cloudwatch_log_metric_filter.devolucion_pendiente.metric_transformation[0].name == "DevolucionesPendientes" && aws_cloudwatch_log_metric_filter.devolucion_pendiente.metric_transformation[0].namespace == "puriy-project-dev/ventas"
    error_message = "La métrica debe llamarse DevolucionesPendientes y vivir en el espacio de ventas del entorno."
  }
}

run "una_devolucion_pendiente_avisa_con_la_primera" {
  command = apply

  assert {
    condition     = aws_cloudwatch_metric_alarm.devolucion_pendiente.metric_name == "DevolucionesPendientes" && aws_cloudwatch_metric_alarm.devolucion_pendiente.namespace == "puriy-project-dev/ventas" && aws_cloudwatch_metric_alarm.devolucion_pendiente.threshold == 1
    error_message = "Una sola devolución pendiente en 10 minutos debe sonar: hay un cliente al que no se le devolvió el dinero."
  }

  assert {
    condition     = aws_cloudwatch_metric_alarm.devolucion_pendiente.treat_missing_data == "notBreaching" && aws_cloudwatch_metric_alarm.devolucion_pendiente.period == 600
    error_message = "Sin devoluciones pendientes no hay datos, y eso es lo normal: un dato que falta no cuenta como alarma."
  }

  assert {
    condition     = length(aws_cloudwatch_metric_alarm.devolucion_pendiente.alarm_actions) == 1 && contains(aws_cloudwatch_metric_alarm.devolucion_pendiente.alarm_actions, aws_sns_topic.this.arn)
    error_message = "La alarma debe avisar al tema de alarmas del entorno."
  }
}

run "una_devolucion_que_sigue_pendiente_mantiene_la_alarma" {
  command = apply

  variables {
    conciliacion = {
      grupo_logs_name         = "/puriy-project/dev/lambda/conciliar-pagos"
      cola_errores_avisos_arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-avisos-pago-errores.fifo"
    }
  }

  assert {
    condition = alltrue([
      aws_cloudwatch_log_metric_filter.devolucion_sigue_pendiente[0].log_group_name == "/puriy-project/dev/lambda/conciliar-pagos",
      aws_cloudwatch_log_metric_filter.devolucion_sigue_pendiente[0].pattern == aws_cloudwatch_log_metric_filter.devolucion_pendiente.pattern,
      aws_cloudwatch_log_metric_filter.devolucion_sigue_pendiente[0].metric_transformation[0].name == aws_cloudwatch_metric_alarm.devolucion_pendiente.metric_name,
      aws_cloudwatch_log_metric_filter.devolucion_sigue_pendiente[0].metric_transformation[0].namespace == aws_cloudwatch_metric_alarm.devolucion_pendiente.namespace,
    ])
    error_message = "Cada reintento que falla en la conciliación debe contar en la misma métrica, para que la alarma no se apague antes de devolver el dinero."
  }
}

run "el_panel_del_pasajero_avisa_si_su_p95_pasa_de_2_segundos" {
  command = apply

  assert {
    condition     = aws_cloudwatch_log_metric_filter.panel.log_group_name == "/puriy-project/dev/api" && aws_cloudwatch_log_metric_filter.panel.pattern == "{ $.msg = \"panel del pasajero atendido\" }" && aws_cloudwatch_log_metric_filter.panel.metric_transformation[0].value == "$.duracionMs"
    error_message = "La métrica del panel debe salir de la duración que la API anota en cada pedido del panel."
  }

  assert {
    condition = (
      aws_cloudwatch_metric_alarm.panel_lento.extended_statistic == "p95"
      && aws_cloudwatch_metric_alarm.panel_lento.threshold == 2000
      && aws_cloudwatch_metric_alarm.panel_lento.comparison_operator == "GreaterThanThreshold"
      && aws_cloudwatch_metric_alarm.panel_lento.metric_name == aws_cloudwatch_log_metric_filter.panel.metric_transformation[0].name
      && aws_cloudwatch_metric_alarm.panel_lento.namespace == aws_cloudwatch_log_metric_filter.panel.metric_transformation[0].namespace
    )
    error_message = "La alarma debe saltar cuando el p95 del panel pasa de 2 segundos."
  }

  assert {
    condition     = aws_cloudwatch_metric_alarm.panel_lento.treat_missing_data == "notBreaching" && aws_cloudwatch_metric_alarm.panel_lento.alarm_actions == toset([aws_sns_topic.this.arn]) && aws_cloudwatch_metric_alarm.panel_lento.ok_actions == toset([aws_sns_topic.this.arn])
    error_message = "La alarma debe avisar al tema, y no saltar cuando nadie abre el panel."
  }
}

run "el_tablero_muestra_el_tiempo_y_las_visitas_del_panel" {
  command = apply

  assert {
    condition = one([
      for widget in jsondecode(aws_cloudwatch_dashboard.this.dashboard_body).widgets : toset([for metrica in widget.properties.metrics : metrica[2].stat])
      if widget.type == "metric" && startswith(widget.properties.title, "Panel del pasajero")
    ]) == toset(["p50", "p95", "SampleCount"])
    error_message = "El tablero debe mostrar el p50 y el p95 del panel, y cuántas veces se abre."
  }

  assert {
    condition = alltrue(flatten([
      for a, uno in jsondecode(aws_cloudwatch_dashboard.this.dashboard_body).widgets : [
        for b, otro in jsondecode(aws_cloudwatch_dashboard.this.dashboard_body).widgets :
        uno.x + uno.width <= otro.x || otro.x + otro.width <= uno.x || uno.y + uno.height <= otro.y || otro.y + otro.height <= uno.y
        if a < b
      ]
    ]))
    error_message = "Ningún gráfico debe quedar encima de otro."
  }
}

run "varias_ventas_fallidas_avisan_al_tema" {
  command = apply

  assert {
    condition     = aws_cloudwatch_log_metric_filter.ventas_fallidas.log_group_name == "/puriy-project/dev/api" && aws_cloudwatch_log_metric_filter.ventas_fallidas.pattern == "{ $.msg = \"venta fallida\" }"
    error_message = "Las ventas fallidas se cuentan con el aviso «venta fallida» de los logs de la API."
  }

  assert {
    condition = (
      aws_cloudwatch_metric_alarm.ventas_fallidas.metric_name == aws_cloudwatch_log_metric_filter.ventas_fallidas.metric_transformation[0].name
      && aws_cloudwatch_metric_alarm.ventas_fallidas.namespace == "puriy-project-dev/ventas"
      && aws_cloudwatch_metric_alarm.ventas_fallidas.threshold == 3
      && aws_cloudwatch_metric_alarm.ventas_fallidas.period == 300
    )
    error_message = "La alarma debe saltar con 3 ventas fallidas en 5 minutos."
  }

  assert {
    condition     = aws_cloudwatch_metric_alarm.ventas_fallidas.treat_missing_data == "notBreaching" && aws_cloudwatch_metric_alarm.ventas_fallidas.alarm_actions == toset([aws_sns_topic.this.arn]) && aws_cloudwatch_metric_alarm.ventas_fallidas.ok_actions == toset([aws_sns_topic.this.arn])
    error_message = "La alarma debe avisar al tema, y no saltar cuando ninguna venta falla."
  }
}
