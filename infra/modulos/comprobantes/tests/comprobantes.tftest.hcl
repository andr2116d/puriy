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
}

variables {
  proyecto = "puriy-project"
  entorno  = "dev"
  cola = {
    arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-ventas-emitir-comprobante.fifo"
    url = "https://sqs.sa-east-1.amazonaws.com/123456789012/puriy-project-dev-ventas-emitir-comprobante.fifo"
  }
  llave_datos = {
    alias = "alias/puriy-project-dev-datos-personales"
    arn   = "arn:aws:kms:sa-east-1:123456789012:key/11111111-1111-1111-1111-111111111111"
  }
  documentos = {
    bucket_id             = "puriy-project-dev-documentos-123456789012"
    secreto_proveedor_arn = "arn:aws:secretsmanager:sa-east-1:123456789012:secret:puriy-project-dev-proveedor-comprobantes-AbCdEf"
    permisos_emitir_json  = "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Sid\":\"EscribirLosDocumentos\",\"Effect\":\"Allow\",\"Action\":\"s3:PutObject\",\"Resource\":\"arn:aws:s3:::puriy-project-dev-documentos-123456789012/ventas/*\"}]}"
  }
  red = {
    vpc_id = "vpc-0123456789abcdef0"
  }
  proxy_grupo_seguridad_id = "sg-0proxy0000000000"
}

run "la_lambda_recibe_su_cola_la_llave_y_los_documentos" {
  command = apply

  assert {
    condition = alltrue([
      output.variables_entorno["COLA_COMPROBANTES_URL"] == var.cola.url,
      output.variables_entorno["LLAVE_DATOS_PERSONALES"] == var.llave_datos.alias,
      output.variables_entorno["BUCKET_DOCUMENTOS"] == var.documentos.bucket_id,
      output.variables_entorno["PROVEEDOR_SECRETO"] == var.documentos.secreto_proveedor_arn,
    ])
    error_message = "La Lambda debe recibir su cola, la llave de los datos, el bucket y el secreto del proveedor."
  }
}

run "solo_descifra_los_datos_y_usa_los_documentos" {
  command = apply

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.permisos.statement :
      sentencia.actions == toset(["kms:Decrypt"]) && sentencia.resources == toset([var.llave_datos.arn])
    ])
    error_message = "La Lambda debe poder descifrar los datos de la venta con su llave, sin cifrar."
  }

  assert {
    condition     = data.aws_iam_policy_document.permisos.source_policy_documents == tolist([var.documentos.permisos_emitir_json])
    error_message = "Los permisos de la Lambda deben sumar los que da el módulo de documentos para emitir."
  }

  assert {
    condition     = output.permisos_json == data.aws_iam_policy_document.permisos.json
    error_message = "El módulo debe entregar la política completa para la Lambda."
  }
}

run "dentro_de_la_vpc_solo_sale_por_https_y_al_proxy" {
  command = apply

  assert {
    condition     = aws_vpc_security_group_egress_rule.proxy[0].referenced_security_group_id == var.proxy_grupo_seguridad_id && aws_vpc_security_group_egress_rule.proxy[0].to_port == 5432
    error_message = "La Lambda debe llegar a PostgreSQL solo en el proxy."
  }

  assert {
    condition     = aws_vpc_security_group_egress_rule.https[0].to_port == 443
    error_message = "La Lambda debe salir por HTTPS a los servicios de AWS."
  }

  assert {
    condition     = output.grupo_seguridad_id == aws_security_group.this[0].id
    error_message = "El grupo de la Lambda debe salir del módulo, para la red de la Lambda y para que el proxy la deje entrar."
  }
}

run "en_local_no_entra_a_ninguna_vpc" {
  command = apply

  variables {
    entorno         = "local"
    red             = null
    variables_extra = { AWS_ENDPOINT_URL_S3 = "http://s3.localhost.localstack.cloud:4566" }
  }

  assert {
    condition     = length(aws_security_group.this) == 0 && output.grupo_seguridad_id == null
    error_message = "Sin red no hay grupo de seguridad."
  }

  assert {
    condition     = output.variables_entorno["AWS_ENDPOINT_URL_S3"] == "http://s3.localhost.localstack.cloud:4566"
    error_message = "En local la Lambda habla con el S3 de LocalStack."
  }
}
