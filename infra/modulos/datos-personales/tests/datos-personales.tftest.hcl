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
}

variables {
  proyecto    = "puriy-project"
  entorno     = "dev"
  rol_api_arn = "arn:aws:iam::123456789012:role/puriy-project-dev-api-tarea"
}

run "la_llave_que_cifra_rota_sola" {
  command = plan

  assert {
    condition     = aws_kms_key.cifrado.enable_key_rotation
    error_message = "La llave que cifra los documentos debe rotar."
  }

  assert {
    condition     = aws_kms_key.huella.key_usage == "GENERATE_VERIFY_MAC"
    error_message = "La huella de los documentos debe salir de una llave HMAC."
  }
}

run "solo_la_api_usa_las_llaves" {
  command = plan

  assert {
    condition = alltrue([
      for sentencia in concat(data.aws_iam_policy_document.cifrado.statement, data.aws_iam_policy_document.huella.statement) :
      alltrue([for p in sentencia.principals : p.identifiers == toset([var.rol_api_arn])])
      if length(setintersection(sentencia.actions, ["kms:Encrypt", "kms:Decrypt", "kms:GenerateMac", "kms:*"])) > 0
    ])
    error_message = "Solo el rol de la tarea de la API debe cifrar, descifrar o calcular huellas."
  }
}

run "las_etiquetas_solo_se_cambian_en_llaves_del_propio_entorno" {
  command = plan

  assert {
    condition = alltrue([
      for sentencia in concat(data.aws_iam_policy_document.cifrado.statement, data.aws_iam_policy_document.huella.statement) :
      anytrue([
        for c in sentencia.condition :
        c.variable == "aws:ResourceTag/Entorno" && contains(c.values, var.entorno)
      ])
      if length(setintersection(sentencia.actions, ["kms:TagResource", "kms:UntagResource"])) > 0
    ])
    error_message = "Poner o quitar etiquetas solo debe valer para llaves del propio entorno."
  }
}
