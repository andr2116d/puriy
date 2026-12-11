mock_provider "aws" {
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

  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_s3_bucket" {
    defaults = {
      arn = "arn:aws:s3:::puriy-project-dev-documentos-123456789012"
    }
  }

  mock_resource "aws_secretsmanager_secret" {
    defaults = {
      arn = "arn:aws:secretsmanager:sa-east-1:123456789012:secret:puriy-project-dev-proveedor-comprobantes-AbCdEf"
    }
  }

  mock_resource "aws_iam_role" {
    defaults = {
      arn = "arn:aws:iam::123456789012:role/puriy-project-dev-emitir-comprobante"
    }
  }

  mock_resource "aws_cloudwatch_log_group" {
    defaults = {
      arn = "arn:aws:logs:sa-east-1:123456789012:log-group:/puriy-project/dev/lambda/emitir-comprobante"
    }
  }

  mock_resource "aws_sqs_queue" {
    defaults = {
      arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-emitir-comprobante-errores"
    }
  }

  mock_resource "aws_lambda_function" {
    defaults = {
      arn = "arn:aws:lambda:sa-east-1:123456789012:function:puriy-project-dev-emitir-comprobante"
    }
  }

  mock_ephemeral "aws_secretsmanager_random_password" {
    defaults = {
      random_password = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
    }
  }
}

variables {
  proyecto = "puriy-project"
  entorno  = "dev"
  codigo = {
    bucket = "puriy-project-artefactos-123456789012"
    clave  = "lambdas/emitir-comprobante/3f2a1b9c.zip"
  }
  cola = {
    arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-ventas-emitir-comprobante.fifo"
    url = "https://sqs.sa-east-1.amazonaws.com/123456789012/puriy-project-dev-ventas-emitir-comprobante.fifo"
  }
  base_datos = {
    host               = "puriy-project-dev.proxy-abc.sa-east-1.rds.amazonaws.com"
    resource_id        = "prx-0123456789abcdef0"
    grupo_seguridad_id = "sg-0proxy0000000000"
  }
  llave_datos = {
    alias = "alias/puriy-project-dev-datos-personales"
    arn   = "arn:aws:kms:sa-east-1:123456789012:key/11111111-1111-1111-1111-111111111111"
  }
  red = {
    vpc_id     = "vpc-0123456789abcdef0"
    subred_ids = ["subnet-0123456789abcdef0", "subnet-0fedcba9876543210"]
  }
  retencion_logs_dias           = 30
  proteccion_borrado_habilitada = true
}

run "la_cola_dispara_la_lambda_que_lee_de_la_base_por_el_proxy" {
  command = apply

  assert {
    condition     = module.funcion.lambda_function_name == "puriy-project-dev-emitir-comprobante"
    error_message = "La Lambda debe llamarse emitir-comprobante en su entorno."
  }

  assert {
    condition = alltrue([
      local.variables_entorno["BASE_DATOS_HOST"] == var.base_datos.host,
      local.variables_entorno["BASE_DATOS_TLS"] == "true",
      local.variables_entorno["BASE_DATOS_USUARIO"] == "puriy_api",
      local.variables_entorno["COLA_COMPROBANTES_URL"] == var.cola.url,
      local.variables_entorno["LLAVE_DATOS_PERSONALES"] == var.llave_datos.alias,
      local.variables_entorno["BUCKET_DOCUMENTOS"] == module.documentos.bucket_id,
      local.variables_entorno["PROVEEDOR_SECRETO"] == module.documentos.secreto_proveedor_arn,
    ])
    error_message = "La Lambda debe recibir el proxy, su cola, la llave de los datos, el bucket y el secreto del proveedor."
  }
}

run "solo_descifra_los_datos_y_entra_a_la_base_como_puriy_api" {
  command = apply

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.permisos.statement :
      sentencia.actions == toset(["kms:Decrypt"]) && sentencia.resources == toset([var.llave_datos.arn])
    ])
    error_message = "La Lambda debe poder descifrar los datos de la venta con su llave, sin cifrar."
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.permisos.statement :
      sentencia.actions == toset(["rds-db:connect"]) && sentencia.resources == toset(["arn:aws:rds-db:sa-east-1:123456789012:dbuser:prx-0123456789abcdef0/puriy_api"])
    ])
    error_message = "La Lambda solo debe entrar por el proxy y como puriy_api."
  }
}

run "dentro_de_la_vpc_solo_sale_por_https_y_al_proxy" {
  command = apply

  assert {
    condition     = aws_vpc_security_group_egress_rule.proxy[0].referenced_security_group_id == var.base_datos.grupo_seguridad_id && aws_vpc_security_group_egress_rule.proxy[0].to_port == 5432
    error_message = "La Lambda debe llegar a PostgreSQL solo en el proxy."
  }

  assert {
    condition     = aws_vpc_security_group_egress_rule.https[0].to_port == 443
    error_message = "La Lambda debe salir por HTTPS a los servicios de AWS."
  }

  assert {
    condition     = output.grupo_seguridad_id == aws_security_group.this[0].id
    error_message = "El grupo de la Lambda debe salir del módulo para que el proxy la deje entrar."
  }
}

run "en_local_no_entra_a_ninguna_vpc" {
  command = apply

  variables {
    entorno = "local"
    red     = null
    base_datos = {
      host        = "postgres"
      resource_id = ""
      contrasena  = "puriy_api"
    }
    variables_extra = { AWS_ENDPOINT_URL_S3 = "http://s3.localhost.localstack.cloud:4566" }
  }

  assert {
    condition     = length(aws_security_group.this) == 0 && output.grupo_seguridad_id == null
    error_message = "Sin red no hay grupo de seguridad."
  }

  assert {
    condition     = local.variables_entorno["BASE_DATOS_TLS"] == "false" && local.variables_entorno["BASE_DATOS_CONTRASENA"] == "puriy_api" && local.variables_entorno["AWS_ENDPOINT_URL_S3"] == "http://s3.localhost.localstack.cloud:4566"
    error_message = "En local la Lambda entra a PostgreSQL con contraseña y sin TLS, y habla con LocalStack."
  }
}
