# Con el provider simulado, apply no crea nada en AWS: solo inventa los ID para poder compararlos.
mock_provider "aws" {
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

  mock_data "aws_region" {
    defaults = {
      region = "sa-east-1"
    }
  }

  # El provider revisa que estos atributos sean ARN de verdad.
  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_cloudwatch_log_group" {
    defaults = {
      arn = "arn:aws:logs:sa-east-1:123456789012:log-group:/puriy-project/dev/funciones/redimensionar-foto"
    }
  }

  mock_resource "aws_sqs_queue" {
    defaults = {
      arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-redimensionar-foto-errores"
    }
  }

  mock_resource "aws_iam_role" {
    defaults = {
      arn = "arn:aws:iam::123456789012:role/puriy-project-dev-redimensionar-foto"
    }
  }

  mock_resource "aws_lambda_function" {
    defaults = {
      arn = "arn:aws:lambda:sa-east-1:123456789012:function:puriy-project-dev-redimensionar-foto"
    }
  }
}

variables {
  proyecto            = "puriy-project"
  entorno             = "dev"
  nombre              = "redimensionar-foto"
  descripcion         = "Crea los tamaños de cada foto nueva de un bus."
  codigo_bucket       = "puriy-project-artefactos"
  codigo_clave        = "funciones/redimensionar-foto/3f2a1b9c.zip"
  retencion_logs_dias = 30
}

run "la_funcion_lleva_el_nombre_del_entorno" {
  command = apply

  assert {
    condition     = aws_lambda_function.this.function_name == "puriy-project-dev-redimensionar-foto"
    error_message = "La función debe llamarse con el prefijo del entorno, el único que el pipeline puede crear."
  }
}

run "corre_go_en_arm" {
  command = apply

  assert {
    condition     = aws_lambda_function.this.runtime == "provided.al2023" && aws_lambda_function.this.handler == "bootstrap" && aws_lambda_function.this.architectures == tolist(["arm64"])
    error_message = "La función debe correr el binario bootstrap de Go en provided.al2023 sobre ARM, que cuesta menos que x86."
  }
}

run "el_codigo_sale_del_bucket_de_artefactos" {
  command = apply

  assert {
    condition     = aws_lambda_function.this.s3_bucket == var.codigo_bucket && aws_lambda_function.this.s3_key == var.codigo_clave
    error_message = "El código debe salir del zip que el pipeline dejó en el bucket de artefactos, así qa y prod corren el mismo que dev."
  }
}

run "la_clave_del_codigo_debe_ser_un_zip" {
  command = plan

  variables {
    codigo_clave = "funciones/redimensionar-foto/bootstrap"
  }

  expect_failures = [var.codigo_clave]
}

run "los_errores_van_a_una_cola_cifrada" {
  command = apply

  assert {
    condition     = one(aws_lambda_function.this.dead_letter_config).target_arn == aws_sqs_queue.errores.arn
    error_message = "Un evento que falla en todos los reintentos debe quedar en la cola de errores, para no perderlo."
  }

  assert {
    condition     = aws_sqs_queue.errores.kms_master_key_id == aws_kms_key.this.arn && aws_sqs_queue.errores.message_retention_seconds == 1209600
    error_message = "La cola de errores debe ir cifrada con la llave de la función y guardar los eventos 14 días, el máximo de SQS."
  }
}

run "los_logs_quedan_cifrados_en_la_ruta_del_entorno" {
  command = apply

  assert {
    condition     = aws_cloudwatch_log_group.this.name == "/puriy-project/dev/funciones/redimensionar-foto" && aws_cloudwatch_log_group.this.kms_key_id == aws_kms_key.this.arn
    error_message = "Los logs deben ir cifrados en /puriy-project/dev/funciones/<nombre>, dentro de la ruta que el pipeline ya puede crear."
  }

  assert {
    condition     = one(aws_lambda_function.this.logging_config).log_group == aws_cloudwatch_log_group.this.name && one(aws_lambda_function.this.logging_config).log_format == "JSON"
    error_message = "La función debe escribir sus logs en JSON en su grupo cifrado, no en el que Lambda crea solo y sin cifrar."
  }
}

run "las_variables_de_entorno_van_cifradas" {
  command = apply

  variables {
    variables_entorno = {
      BUCKET = "puriy-project-dev-medios"
    }
  }

  assert {
    condition     = aws_lambda_function.this.kms_key_arn == aws_kms_key.this.arn && one(aws_lambda_function.this.environment).variables["BUCKET"] == "puriy-project-dev-medios"
    error_message = "Las variables de entorno deben llegar a la función cifradas con su llave."
  }
}

run "registra_las_trazas" {
  command = apply

  assert {
    condition     = one(aws_lambda_function.this.tracing_config).mode == "Active"
    error_message = "La función debe enviar sus trazas a X-Ray para seguir un evento de punta a punta."
  }
}

run "solo_lambda_asume_el_rol_de_su_funcion" {
  command = apply

  assert {
    condition     = one(data.aws_iam_policy_document.confianza.statement).principals == toset([{ type = "Service", identifiers = toset(["lambda.amazonaws.com"]) }])
    error_message = "Solo el servicio Lambda debe poder asumir el rol de la función."
  }

  assert {
    condition     = anytrue([for c in one(data.aws_iam_policy_document.confianza.statement).condition : c.variable == "aws:SourceAccount" && contains(c.values, "123456789012")])
    error_message = "El rol solo debe servir a funciones de la propia cuenta."
  }
}

run "el_rol_no_tiene_comodines" {
  command = apply

  variables {
    permisos = [
      {
        sid       = "LeerOriginales"
        actions   = ["s3:GetObject"]
        resources = ["arn:aws:s3:::puriy-project-dev-medios/originales/*"]
      },
    ]
  }

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.permisos.statement :
      declaracion.resources == toset(["*"]) ? declaracion.actions == toset(["xray:PutTelemetryRecords", "xray:PutTraceSegments"]) : alltrue([for accion in declaracion.actions : !endswith(accion, "*")])
    ])
    error_message = "El rol solo puede usar * como recurso en X-Ray, que no acepta otro, y ninguna acción con comodín."
  }

  assert {
    condition     = contains([for declaracion in data.aws_iam_policy_document.permisos.statement : declaracion.sid], "LeerOriginales")
    error_message = "Los permisos que pide quien usa el módulo deben llegar al rol de la función."
  }
}

run "rechaza_permisos_con_comodines" {
  command = plan

  variables {
    permisos = [
      {
        sid       = "TodoS3"
        actions   = ["s3:*"]
        resources = ["*"]
      },
    ]
  }

  expect_failures = [var.permisos]
}
