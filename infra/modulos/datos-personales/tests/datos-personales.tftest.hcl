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

run "otros_roles_solo_descifran" {
  command = plan

  variables {
    roles_descifrar_arns = ["arn:aws:iam::123456789012:role/puriy-project-dev-emitir-comprobante"]
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.cifrado.statement :
      sentencia.actions == toset(["kms:Decrypt"]) && anytrue([for principal in sentencia.principals : contains(principal.identifiers, "arn:aws:iam::123456789012:role/puriy-project-dev-emitir-comprobante")])
    ])
    error_message = "La Lambda de comprobantes debe poder descifrar los datos de la venta, y nada más."
  }

  assert {
    condition = alltrue([
      for sentencia in data.aws_iam_policy_document.huella.statement :
      alltrue([for principal in sentencia.principals : !contains(principal.identifiers, "arn:aws:iam::123456789012:role/puriy-project-dev-emitir-comprobante")])
    ])
    error_message = "Quien solo descifra no calcula huellas."
  }
}

run "sin_otros_roles_solo_la_api_descifra" {
  command = plan

  assert {
    condition     = length([for sentencia in data.aws_iam_policy_document.cifrado.statement : sentencia if sentencia.sid == "OtrosRolesSoloDescifran"]) == 0
    error_message = "Sin roles declarados no debe haber otra sentencia que descifre."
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
