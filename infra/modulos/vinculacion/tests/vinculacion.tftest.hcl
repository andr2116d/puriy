mock_provider "aws" {
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }
}

variables {
  acceso_base_datos = {
    permisos_json = "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Sid\":\"EntrarALaBaseComoPuriyApi\",\"Effect\":\"Allow\",\"Action\":\"rds-db:connect\",\"Resource\":\"arn:aws:rds-db:sa-east-1:123456789012:dbuser:prx-0123456789abcdef0/puriy_api\"}]}"
    variables_entorno = {
      BASE_DATOS_HOST    = "puriy-project-dev.proxy-abc.sa-east-1.rds.amazonaws.com"
      BASE_DATOS_NOMBRE  = "puriy"
      BASE_DATOS_USUARIO = "puriy_api"
      BASE_DATOS_TLS     = "true"
    }
  }
  llave_huella = {
    alias = "alias/puriy-project-dev-datos-personales-huella"
    arn   = "arn:aws:kms:sa-east-1:123456789012:key/22222222-2222-2222-2222-222222222222"
  }
}

run "la_lambda_recibe_la_base_y_la_llave_de_huellas" {
  command = apply

  assert {
    condition = alltrue([
      output.variables_entorno["BASE_DATOS_HOST"] == var.acceso_base_datos.variables_entorno["BASE_DATOS_HOST"],
      output.variables_entorno["LLAVE_HUELLA"] == var.llave_huella.alias,
    ])
    error_message = "La Lambda debe recibir la base y la llave con la que calcula las huellas."
  }
}

run "solo_calcula_huellas_y_entra_a_la_base" {
  command = apply

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.permisos.statement :
      sentencia.actions == toset(["kms:GenerateMac"]) && sentencia.resources == toset([var.llave_huella.arn])
    ])
    error_message = "La Lambda solo debe calcular huellas con su llave."
  }

  assert {
    condition = alltrue([
      for sentencia in data.aws_iam_policy_document.permisos.statement :
      length(setintersection(sentencia.actions, ["kms:Decrypt", "kms:Encrypt", "kms:*"])) == 0
    ])
    error_message = "La Lambda no debe leer ni cifrar datos personales: le basta la huella para encontrar las compras."
  }

  assert {
    condition     = data.aws_iam_policy_document.permisos.source_policy_documents == tolist([var.acceso_base_datos.permisos_json])
    error_message = "Los permisos de la Lambda deben sumar los de la base."
  }

  assert {
    condition     = output.permisos_json == data.aws_iam_policy_document.permisos.json
    error_message = "El módulo debe entregar la política completa para la Lambda."
  }
}
