mock_provider "aws" {
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

}

variables {
  cola = {
    arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-ventas-emitir-comprobante.fifo"
    url = "https://sqs.sa-east-1.amazonaws.com/123456789012/puriy-project-dev-ventas-emitir-comprobante.fifo"
  }
  acceso_base_datos = {
    permisos_json = "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Sid\":\"EntrarALaBaseComoPuriyApi\",\"Effect\":\"Allow\",\"Action\":\"rds-db:connect\",\"Resource\":\"arn:aws:rds-db:sa-east-1:123456789012:dbuser:prx-0123456789abcdef0/puriy_api\"}]}"
    variables_entorno = {
      BASE_DATOS_HOST    = "puriy-project-dev.proxy-abc.sa-east-1.rds.amazonaws.com"
      BASE_DATOS_NOMBRE  = "puriy"
      BASE_DATOS_USUARIO = "puriy_api"
      BASE_DATOS_TLS     = "true"
    }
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
}

run "la_lambda_recibe_el_proxy_su_cola_la_llave_y_los_documentos" {
  command = apply

  assert {
    condition = alltrue([
      output.variables_entorno["BASE_DATOS_HOST"] == var.acceso_base_datos.variables_entorno["BASE_DATOS_HOST"],
      output.variables_entorno["BASE_DATOS_TLS"] == "true",
      output.variables_entorno["COLA_COMPROBANTES_URL"] == var.cola.url,
      output.variables_entorno["LLAVE_DATOS_PERSONALES"] == var.llave_datos.alias,
      output.variables_entorno["BUCKET_DOCUMENTOS"] == var.documentos.bucket_id,
      output.variables_entorno["PROVEEDOR_SECRETO"] == var.documentos.secreto_proveedor_arn,
      !contains(keys(output.variables_entorno), "BASE_DATOS_CONTRASENA"),
    ])
    error_message = "La Lambda debe recibir el proxy, su cola, la llave de los datos, el bucket y el secreto del proveedor, sin contraseña de la base."
  }
}

run "solo_descifra_los_datos_y_suma_los_permisos_de_la_base_y_los_documentos" {
  command = apply

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.permisos.statement :
      sentencia.actions == toset(["kms:Decrypt"]) && sentencia.resources == toset([var.llave_datos.arn])
    ])
    error_message = "La Lambda debe poder descifrar los datos de la venta con su llave, sin cifrar."
  }

  assert {
    condition     = data.aws_iam_policy_document.permisos.source_policy_documents == tolist([var.documentos.permisos_emitir_json, var.acceso_base_datos.permisos_json])
    error_message = "Los permisos de la Lambda deben sumar los que dan los módulos de documentos y de acceso a la base."
  }

  assert {
    condition     = output.permisos_json == data.aws_iam_policy_document.permisos.json
    error_message = "El módulo debe entregar la política completa para la Lambda."
  }
}

run "en_local_habla_con_localstack" {
  command = apply

  variables {
    acceso_base_datos = {
      permisos_json     = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
      variables_entorno = { BASE_DATOS_HOST = "postgres", BASE_DATOS_TLS = "false", BASE_DATOS_CONTRASENA = "puriy_api" }
    }
    variables_extra = { AWS_ENDPOINT_URL_S3 = "http://s3.localhost.localstack.cloud:4566" }
  }

  assert {
    condition     = output.variables_entorno["BASE_DATOS_TLS"] == "false" && output.variables_entorno["BASE_DATOS_CONTRASENA"] == "puriy_api" && output.variables_entorno["AWS_ENDPOINT_URL_S3"] == "http://s3.localhost.localstack.cloud:4566"
    error_message = "En local la Lambda recibe las variables de la base del contenedor y habla con LocalStack."
  }
}
