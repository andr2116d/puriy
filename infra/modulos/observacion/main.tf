locals {
  nombre = "${var.proyecto}-${var.entorno}"
}

data "aws_caller_identity" "this" {}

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

  # CloudWatch publica en el tema a nombre de la cuenta de la alarma; sin este permiso SNS rechaza el
  # aviso porque no puede cifrarlo.
  statement {
    sid       = "CloudWatchPublicaLasAlarmas"
    actions   = ["kms:Decrypt", "kms:GenerateDataKey*"]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["cloudwatch.amazonaws.com"]
    }
  }
}

resource "aws_kms_key" "this" {
  description             = "Cifra los avisos de las alarmas de ${local.nombre}."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave.json

  tags = {
    Name = "${local.nombre}-alarmas"
  }
}

resource "aws_kms_alias" "this" {
  name          = "alias/${local.nombre}-alarmas"
  target_key_id = aws_kms_key.this.key_id
}

# Normal y no FIFO: las acciones de una alarma de CloudWatch no aceptan un tema FIFO.
resource "aws_sns_topic" "this" {
  name              = "${local.nombre}-alarmas"
  fifo_topic        = false
  kms_master_key_id = aws_kms_key.this.arn

  tags = {
    Name = "${local.nombre}-alarmas"
  }
}