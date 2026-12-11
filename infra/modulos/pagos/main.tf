locals {
  nombre = "${var.proyecto}-${var.entorno}-culqi"
  # La pasarela es simulada, así que su llave se inventa. Con la llave real de Culqi se subiría este
  # número después de escribirla, para que Terraform no la reemplace.
  version_llave = 1
}

data "aws_caller_identity" "this" {}

data "aws_region" "this" {}

data "aws_iam_policy_document" "llave" {
  #checkov:skip=CKV_AWS_109:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_111:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_356:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso

  statement {
    sid       = "CuentaAdministraLaLlave"
    actions   = ["kms:*"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${data.aws_caller_identity.this.account_id}:root"]
    }
  }
}

resource "aws_kms_key" "this" {
  description             = "Cifra la llave de la pasarela de pagos de ${local.nombre}."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave.json

  tags = {
    Name = local.nombre
  }
}

resource "aws_kms_alias" "this" {
  name          = "alias/${local.nombre}"
  target_key_id = aws_kms_key.this.key_id
}

resource "aws_secretsmanager_secret" "this" {
  #checkov:skip=CKV2_AWS_57:la rota quien administra la cuenta de Culqi; AWS no puede pedirle una llave nueva a la pasarela
  name        = local.nombre
  description = "Llave secreta de la pasarela de pagos de ${var.entorno}."
  kms_key_id  = aws_kms_key.this.arn
  # Sin protección el entorno se vuelve a crear seguido y el nombre debe quedar libre de inmediato.
  recovery_window_in_days = var.proteccion_borrado_habilitada ? 7 : 0

  tags = {
    Name = local.nombre
  }
}

# La llave nace aquí y va al secreto sin pasar por el plan ni quedar en el estado.
ephemeral "aws_secretsmanager_random_password" "this" {
  password_length     = 32
  exclude_punctuation = true
}

resource "aws_secretsmanager_secret_version" "this" {
  secret_id                = aws_secretsmanager_secret.this.id
  secret_string_wo         = "sk_simulada_${ephemeral.aws_secretsmanager_random_password.this.random_password}"
  secret_string_wo_version = local.version_llave
}

data "aws_iam_policy_document" "leer" {
  statement {
    sid       = "LeerLaLlaveDeLaPasarela"
    actions   = ["secretsmanager:GetSecretValue"]
    resources = [aws_secretsmanager_secret.this.arn]
  }

  statement {
    sid       = "DescifrarlaSoloPorSecretsManager"
    actions   = ["kms:Decrypt"]
    resources = [aws_kms_key.this.arn]

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["secretsmanager.${data.aws_region.this.region}.amazonaws.com"]
    }
  }
}

resource "aws_iam_role_policy" "leer" {
  count = var.rol_api_name == null ? 0 : 1

  name   = "llave-de-la-pasarela"
  role   = var.rol_api_name
  policy = data.aws_iam_policy_document.leer.json
}
