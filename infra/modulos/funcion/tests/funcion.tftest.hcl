# Con el provider simulado, apply no crea nada en AWS: solo inventa los ID para poder compararlos.
mock_provider "aws" {
  mock_resource "aws_security_group" {
    defaults = {
      id = "sg-0lambda000000000"
    }
  }

  mock_data "aws_region" {
    defaults = {
      region = "sa-east-1"
    }
  }

  # El simulador inventa texto al azar como JSON de las políticas; el provider exige un JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  mock_data "aws_caller_identity" {
    defaults = {
      account_id = "123456789012"
    }
  }

  # El provider revisa que estos atributos sean ARN de verdad.
  mock_resource "aws_iam_role" {
    defaults = {
      arn = "arn:aws:iam::123456789012:role/puriy-project-dev-redimensionar-foto"
    }
  }

  mock_resource "aws_cloudwatch_log_group" {
    defaults = {
      arn = "arn:aws:logs:sa-east-1:123456789012:log-group:/puriy-project/dev/lambda/redimensionar-foto"
    }
  }

  mock_resource "aws_sqs_queue" {
    defaults = {
      arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-redimensionar-foto-errores"
    }
  }

  mock_resource "aws_lambda_function" {
    defaults = {
      arn = "arn:aws:lambda:sa-east-1:123456789012:function:puriy-project-dev-redimensionar-foto"
    }
  }
}

variables {
  proyecto    = "puriy-project"
  entorno     = "dev"
  nombre      = "redimensionar-foto"
  descripcion = "Crea las versiones chicas de cada foto de un bus."
  codigo = {
    bucket = "puriy-project-artefactos-123456789012"
    clave  = "lambdas/redimensionar-foto/3f2a1b9c.zip"
  }
  permisos_json       = "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Effect\":\"Allow\",\"Action\":\"s3:GetObject\",\"Resource\":\"arn:aws:s3:::puriy-project-dev-medios/*\"}]}"
  retencion_logs_dias = 30
}

run "la_lambda_corre_go_en_arm_con_su_codigo" {
  command = apply

  assert {
    condition     = aws_lambda_function.this.function_name == "puriy-project-dev-redimensionar-foto" && aws_lambda_function.this.runtime == "provided.al2023" && aws_lambda_function.this.handler == "bootstrap"
    error_message = "La Lambda debe correr el binario bootstrap de Go con el nombre de su entorno."
  }

  assert {
    condition     = tolist(aws_lambda_function.this.architectures) == tolist(["arm64"])
    error_message = "La Lambda debe correr en ARM, que cuesta menos y arranca rápido."
  }

  assert {
    condition     = aws_lambda_function.this.s3_bucket == var.codigo.bucket && aws_lambda_function.this.s3_key == var.codigo.clave
    error_message = "El código debe salir del zip que el pipeline sube una sola vez para los tres entornos."
  }

  assert {
    condition     = one(aws_lambda_function.this.tracing_config).mode == "Active"
    error_message = "Cada invocación debe dejar su traza en X-Ray."
  }
}

run "la_lambda_tiene_su_propio_rol_y_solo_lo_asume_lambda" {
  command = apply

  assert {
    condition     = aws_lambda_function.this.role == aws_iam_role.this.arn && aws_iam_role.this.name == "puriy-project-dev-redimensionar-foto"
    error_message = "Cada Lambda debe tener su propio rol, con el nombre de su entorno."
  }

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.confianza.statement :
      anytrue([for principal in declaracion.principals : principal.identifiers == toset(["lambda.amazonaws.com"])])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:SourceAccount" && condicion.values == tolist(["123456789012"])])
    ])
    error_message = "El rol solo lo debe poder asumir Lambda de esta cuenta."
  }

  assert {
    condition     = aws_iam_role_policy.permisos[0].policy == var.permisos_json
    error_message = "La Lambda debe recibir solo los permisos que pide su historia."
  }
}

run "los_logs_van_a_la_ruta_del_entorno" {
  command = apply

  assert {
    condition     = aws_cloudwatch_log_group.this.name == "/puriy-project/dev/lambda/redimensionar-foto" && aws_cloudwatch_log_group.this.retention_in_days == 30
    error_message = "Los logs deben ir a /puriy-project/dev/lambda/<nombre>, la ruta que el pipeline ya puede crear."
  }

  assert {
    condition     = one(aws_lambda_function.this.logging_config).log_group == aws_cloudwatch_log_group.this.name
    error_message = "La Lambda debe escribir en su grupo de logs."
  }

  assert {
    condition     = one(aws_lambda_function.this.logging_config).log_format == "JSON"
    error_message = "La Lambda debe escribir sus logs en JSON, como la API."
  }

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.logs.statement :
      declaracion.resources == toset(["${aws_cloudwatch_log_group.this.arn}:*"]) if contains(declaracion.actions, "logs:PutLogEvents")
    ])
    error_message = "El rol solo debe poder escribir en el grupo de logs de su Lambda."
  }

  assert {
    condition     = output.grupo_logs_name == aws_cloudwatch_log_group.this.name
    error_message = "El módulo debe dar su grupo de logs, para contar en él lo que la Lambda registra."
  }
}

run "una_invocacion_asincrona_que_falla_queda_en_su_cola_de_errores" {
  command = apply

  assert {
    condition     = one(aws_lambda_function.this.dead_letter_config).target_arn == aws_sqs_queue.errores.arn && aws_sqs_queue.errores.message_retention_seconds == 1209600
    error_message = "Lo que falla después de los reintentos debe quedar 14 días en su cola de errores."
  }

  assert {
    condition     = aws_sqs_queue.errores.sqs_managed_sse_enabled
    error_message = "La cola de errores debe estar cifrada."
  }
}

run "sin_permisos_propios_no_hay_politica_extra" {
  command = apply

  variables {
    permisos_json = null
  }

  assert {
    condition     = length(aws_iam_role_policy.permisos) == 0
    error_message = "Una Lambda sin permisos propios no debe tener una política vacía."
  }
}

run "dentro_de_la_vpc_usa_las_subredes_privadas_con_su_propio_grupo" {
  command = apply

  variables {
    red = {
      vpc_id     = "vpc-0123456789abcdef0"
      subred_ids = ["subnet-0123456789abcdef0", "subnet-0fedcba9876543210"]
    }
    proxy_grupo_seguridad_id = "sg-0proxy0000000000"
  }

  assert {
    condition     = toset(one(aws_lambda_function.this.vpc_config).subnet_ids) == toset(["subnet-0123456789abcdef0", "subnet-0fedcba9876543210"]) && one(aws_lambda_function.this.vpc_config).security_group_ids == toset([aws_security_group.this[0].id])
    error_message = "Una Lambda que llega a la base debe correr en las subredes privadas con su propio grupo de seguridad."
  }

  assert {
    condition     = aws_security_group.this[0].name == "puriy-project-dev-redimensionar-foto" && aws_security_group.this[0].vpc_id == "vpc-0123456789abcdef0" && output.grupo_seguridad_id == aws_security_group.this[0].id
    error_message = "El grupo debe llamarse como la Lambda, vivir en su VPC y salir del módulo para que el proxy la deje entrar."
  }

  assert {
    condition     = aws_vpc_security_group_egress_rule.https[0].to_port == 443 && aws_vpc_security_group_egress_rule.proxy[0].to_port == 5432 && aws_vpc_security_group_egress_rule.proxy[0].referenced_security_group_id == "sg-0proxy0000000000"
    error_message = "La Lambda solo debe salir por HTTPS a AWS y a PostgreSQL en el proxy."
  }

  assert {
    condition = alltrue([
      for descripcion in [aws_security_group.this[0].description, aws_vpc_security_group_egress_rule.https[0].description, aws_vpc_security_group_egress_rule.proxy[0].description] :
      can(regex("^[a-zA-Z0-9. _:/()#,@+=&;{}!$*-]*$", descripcion))
    ])
    error_message = "EC2 rechaza la descripción de un grupo o una regla con tildes u otros caracteres fuera de los que acepta."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.red.statement :
      contains(declaracion.actions, "ec2:CreateNetworkInterface")
    ]) && length(aws_iam_role_policy.red) == 1
    error_message = "Dentro de la VPC, la Lambda necesita crear su interfaz de red."
  }
}

run "fuera_de_la_vpc_no_tiene_permisos_de_red" {
  command = apply

  assert {
    condition     = length(aws_lambda_function.this.vpc_config) == 0 && length(aws_iam_role_policy.red) == 0 && length(aws_security_group.this) == 0 && output.grupo_seguridad_id == null
    error_message = "Una Lambda fuera de la VPC no debe tener interfaz de red, ni permisos para crearla, ni grupo de seguridad."
  }
}

run "una_cola_la_dispara_y_le_devuelve_solo_lo_que_fallo" {
  command = apply

  variables {
    cola = {
      arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-ventas-emitir-comprobante.fifo"
    }
  }

  assert {
    condition     = one(aws_lambda_event_source_mapping.cola).event_source_arn == var.cola.arn && one(aws_lambda_event_source_mapping.cola).function_response_types == toset(["ReportBatchItemFailures"]) && one(aws_lambda_event_source_mapping.cola).batch_size == 10
    error_message = "La cola debe disparar la Lambda en lotes de 10 y repetir solo los mensajes que fallaron."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.cola.statement :
      declaracion.resources == toset([var.cola.arn]) && declaracion.actions == toset(["sqs:ChangeMessageVisibility", "sqs:DeleteMessage", "sqs:GetQueueAttributes", "sqs:ReceiveMessage"])
    ]) && length(aws_iam_role_policy.cola) == 1
    error_message = "La Lambda solo debe leer, borrar y postergar los mensajes de su cola."
  }
}

run "sin_cola_no_hay_disparador_ni_permisos_de_sqs" {
  command = apply

  assert {
    condition     = length(aws_lambda_event_source_mapping.cola) == 0 && length(aws_iam_role_policy.cola) == 0
    error_message = "Una Lambda sin cola no debe leer ninguna."
  }
}

run "solo_invocan_los_servicios_declarados_y_desde_su_recurso" {
  command = apply

  variables {
    invocadores = {
      bucket-de-fotos = {
        servicio   = "s3.amazonaws.com"
        origen_arn = "arn:aws:s3:::puriy-project-dev-medios-123456789012"
      }
    }
  }

  assert {
    condition = (
      aws_lambda_permission.invocador["bucket-de-fotos"].principal == "s3.amazonaws.com"
      && aws_lambda_permission.invocador["bucket-de-fotos"].source_arn == "arn:aws:s3:::puriy-project-dev-medios-123456789012"
      && aws_lambda_permission.invocador["bucket-de-fotos"].source_account == "123456789012"
      && aws_lambda_permission.invocador["bucket-de-fotos"].action == "lambda:InvokeFunction"
    )
    error_message = "Cada invocador debe poder llamar a la Lambda solo desde su recurso y desde esta cuenta."
  }
}

run "sin_invocadores_nadie_mas_la_llama" {
  command = apply

  assert {
    condition     = length(aws_lambda_permission.invocador) == 0
    error_message = "Sin invocadores declarados, ningún servicio debe poder llamar a la Lambda por su cuenta."
  }
}

run "rechaza_un_nombre_con_mayusculas_o_espacios" {
  command = plan

  variables {
    nombre = "Redimensionar Foto"
  }

  expect_failures = [var.nombre]
}

run "rechaza_un_zip_fuera_de_la_carpeta_de_lambdas" {
  command = plan

  variables {
    codigo = {
      bucket = "puriy-project-artefactos-123456789012"
      clave  = "otra-cosa/redimensionar-foto.zip"
    }
  }

  expect_failures = [var.codigo]
}

run "rechaza_una_memoria_que_lambda_no_acepta" {
  command = plan

  variables {
    memoria_mb = 64
  }

  expect_failures = [var.memoria_mb]
}

run "rechaza_un_tiempo_limite_mayor_a_15_minutos" {
  command = plan

  variables {
    tiempo_limite_segundos = 901
  }

  expect_failures = [var.tiempo_limite_segundos]
}

run "con_base_entra_por_el_proxy_como_puriy_api_con_iam_y_tls" {
  command = apply

  variables {
    base_datos = {
      host        = "puriy-project-dev.proxy-abc.sa-east-1.rds.amazonaws.com"
      resource_id = "prx-0123456789abcdef0"
    }
  }

  assert {
    condition = alltrue([
      aws_lambda_function.this.environment[0].variables["BASE_DATOS_HOST"] == "puriy-project-dev.proxy-abc.sa-east-1.rds.amazonaws.com",
      aws_lambda_function.this.environment[0].variables["BASE_DATOS_NOMBRE"] == "puriy",
      aws_lambda_function.this.environment[0].variables["BASE_DATOS_USUARIO"] == "puriy_api",
      aws_lambda_function.this.environment[0].variables["BASE_DATOS_TLS"] == "true",
      !contains(keys(aws_lambda_function.this.environment[0].variables), "BASE_DATOS_CONTRASENA"),
    ])
    error_message = "La Lambda debe recibir el proxy, la base y el usuario, con TLS y sin contraseña."
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.base_datos.statement :
      sentencia.actions == toset(["rds-db:connect"]) && sentencia.resources == toset(["arn:aws:rds-db:sa-east-1:123456789012:dbuser:prx-0123456789abcdef0/puriy_api"])
    ])
    error_message = "La Lambda solo debe entrar por el proxy y como puriy_api."
  }
}

run "en_local_entra_a_la_base_con_contrasena_y_sin_tls" {
  command = apply

  variables {
    variables_entorno = { BASE_DATOS_HOST = "otra" }
    base_datos = {
      host        = "postgres"
      resource_id = "local"
      contrasena  = "puriy_api"
    }
  }

  assert {
    condition = alltrue([
      aws_lambda_function.this.environment[0].variables["BASE_DATOS_HOST"] == "postgres",
      aws_lambda_function.this.environment[0].variables["BASE_DATOS_TLS"] == "false",
      aws_lambda_function.this.environment[0].variables["BASE_DATOS_CONTRASENA"] == "puriy_api",
    ])
    error_message = "En local la Lambda entra al contenedor con contraseña y sin TLS, y la base no se cambia desde las variables propias."
  }
}

run "sin_base_no_hay_permiso_ni_variables_de_la_base" {
  command = apply

  assert {
    condition     = length(aws_iam_role_policy.base_datos) == 0
    error_message = "Sin base, la Lambda no debe poder entrar a ninguna."
  }
}
