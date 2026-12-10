locals {
  nombre = "${var.proyecto}-${var.entorno}-datos-personales"
  # La cuenta administra las llaves, para no quedarse sin acceso a ellas, pero no puede usarlas.
  administrar = [
    "kms:CancelKeyDeletion", "kms:CreateAlias", "kms:CreateGrant", "kms:DeleteAlias", "kms:DescribeKey",
    "kms:DisableKey", "kms:DisableKeyRotation", "kms:EnableKey", "kms:EnableKeyRotation", "kms:GetKeyPolicy",
    "kms:GetKeyRotationStatus", "kms:ListAliases", "kms:ListGrants", "kms:ListKeyPolicies", "kms:ListResourceTags",
    "kms:PutKeyPolicy", "kms:RevokeGrant", "kms:ScheduleKeyDeletion", "kms:UpdateAlias", "kms:UpdateKeyDescription",
  ]
}

data "aws_caller_identity" "this" {}

data "aws_iam_policy_document" "cifrado" {
  #checkov:skip=CKV_AWS_109:en una política de llave el recurso * es la propia llave
  #checkov:skip=CKV_AWS_111:en una política de llave el recurso * es la propia llave
  #checkov:skip=CKV_AWS_356:en una política de llave el recurso * es la propia llave

  statement {
    sid       = "LaCuentaAdministraLaLlave"
    actions   = local.administrar
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${data.aws_caller_identity.this.account_id}:root"]
    }
  }

  # Las etiquetas deciden qué entorno puede tocar cada llave, por eso solo se cambian en las propias.
  statement {
    sid       = "LaCuentaEtiquetaSoloLasLlavesDelEntorno"
    actions   = ["kms:TagResource", "kms:UntagResource"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${data.aws_caller_identity.this.account_id}:root"]
    }

    condition {
      test     = "StringEqualsIfExists"
      variable = "aws:ResourceTag/Entorno"
      values   = [var.entorno]
    }
  }

  statement {
    sid       = "LaApiCifraYDescifra"
    actions   = ["kms:Decrypt", "kms:Encrypt"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = [var.rol_api_arn]
    }
  }

  # Quien lee los datos de una venta ya guardada, como la Lambda de comprobantes, no los cifra.
  dynamic "statement" {
    for_each = length(var.roles_descifrar_arns) > 0 ? [true] : []

    content {
      sid       = "OtrosRolesSoloDescifran"
      actions   = ["kms:Decrypt"]
      resources = ["*"]

      principals {
        type        = "AWS"
        identifiers = var.roles_descifrar_arns
      }
    }
  }
}

data "aws_iam_policy_document" "huella" {
  #checkov:skip=CKV_AWS_109:en una política de llave el recurso * es la propia llave
  #checkov:skip=CKV_AWS_111:en una política de llave el recurso * es la propia llave
  #checkov:skip=CKV_AWS_356:en una política de llave el recurso * es la propia llave

  statement {
    sid       = "LaCuentaAdministraLaLlave"
    actions   = local.administrar
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${data.aws_caller_identity.this.account_id}:root"]
    }
  }

  # Las etiquetas deciden qué entorno puede tocar cada llave, por eso solo se cambian en las propias.
  statement {
    sid       = "LaCuentaEtiquetaSoloLasLlavesDelEntorno"
    actions   = ["kms:TagResource", "kms:UntagResource"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${data.aws_caller_identity.this.account_id}:root"]
    }

    condition {
      test     = "StringEqualsIfExists"
      variable = "aws:ResourceTag/Entorno"
      values   = [var.entorno]
    }
  }

  statement {
    sid       = "LaApiCalculaHuellas"
    actions   = ["kms:GenerateMac"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = [var.rol_api_arn]
    }
  }
}

resource "aws_kms_key" "cifrado" {
  description             = "Cifra los datos de los pasajeros de ${local.nombre}."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.cifrado.json

  tags = {
    Name = local.nombre
  }
}

resource "aws_kms_alias" "cifrado" {
  name          = "alias/${local.nombre}"
  target_key_id = aws_kms_key.cifrado.key_id
}

# La huella deja saber si un documento ya viaja sin guardarlo legible. Debe ser siempre la misma para
# el mismo documento, por eso esta llave no rota: AWS tampoco rota las llaves HMAC.
resource "aws_kms_key" "huella" {
  #checkov:skip=CKV_AWS_7:las llaves HMAC no admiten rotación automática
  description              = "Calcula la huella de los documentos de ${local.nombre}."
  customer_master_key_spec = "HMAC_256"
  key_usage                = "GENERATE_VERIFY_MAC"
  deletion_window_in_days  = 30
  policy                   = data.aws_iam_policy_document.huella.json

  tags = {
    Name = "${local.nombre}-huella"
  }
}

resource "aws_kms_alias" "huella" {
  name          = "alias/${local.nombre}-huella"
  target_key_id = aws_kms_key.huella.key_id
}
