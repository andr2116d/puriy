locals {
  nombre = "${var.proyecto}-${var.entorno}-datos-personales"
  # La cuenta administra las llaves, para no quedarse sin acceso a ellas, pero no puede usarlas.
  administrar = [
    "kms:CancelKeyDeletion", "kms:CreateAlias", "kms:CreateGrant", "kms:DeleteAlias", "kms:DescribeKey",
    "kms:DisableKey", "kms:DisableKeyRotation", "kms:EnableKey", "kms:EnableKeyRotation", "kms:GetKeyPolicy",
    "kms:GetKeyRotationStatus", "kms:ListAliases", "kms:ListGrants", "kms:ListKeyPolicies", "kms:ListResourceTags",
    "kms:PutKeyPolicy", "kms:RevokeGrant", "kms:ScheduleKeyDeletion", "kms:TagResource", "kms:UntagResource",
    "kms:UpdateAlias", "kms:UpdateKeyDescription",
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

  statement {
    sid       = "LaApiCifraYDescifra"
    actions   = ["kms:Decrypt", "kms:Encrypt"]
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
