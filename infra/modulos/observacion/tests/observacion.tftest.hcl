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