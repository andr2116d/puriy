mock_provider "aws" {
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }
}

variables {
  llave_huella = {
    alias = "alias/puriy-project-dev-datos-personales-huella"
    arn   = "arn:aws:kms:sa-east-1:123456789012:key/22222222-2222-2222-2222-222222222222"
  }
}

run "la_lambda_recibe_la_llave_de_huellas" {
  command = apply

  assert {
    condition     = output.variables_entorno == { LLAVE_HUELLA = var.llave_huella.alias }
    error_message = "La Lambda debe recibir la llave con la que calcula las huellas."
  }
}

run "solo_calcula_huellas" {
  command = apply

  assert {
    condition = alltrue([
      for sentencia in data.aws_iam_policy_document.permisos.statement :
      sentencia.actions == toset(["kms:GenerateMac"]) && sentencia.resources == toset([var.llave_huella.arn])
    ])
    error_message = "La Lambda solo debe calcular huellas con su llave: no lee ni cifra datos personales."
  }

  assert {
    condition     = output.permisos_json == data.aws_iam_policy_document.permisos.json
    error_message = "El módulo debe entregar la política completa para la Lambda."
  }
}
