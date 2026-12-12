data "aws_caller_identity" "this" {}

# Todos los correos de la venta salen por aquí: exige TLS hasta el servidor del pasajero, deja de
# mandar a quien rebotó o se quejó y avisa esos casos al tema de rebotes.
resource "aws_sesv2_configuration_set" "this" {
  configuration_set_name = local.nombre

  delivery_options {
    tls_policy = "REQUIRE"
  }

  reputation_options {
    reputation_metrics_enabled = true
  }

  sending_options {
    sending_enabled = true
  }

  suppression_options {
    suppressed_reasons = ["BOUNCE", "COMPLAINT"]
  }

  tags = {
    Name = local.nombre
  }
}

# Los avisos llevan la dirección del pasajero, por eso el tema se cifra con una llave propia. La llave
# administrada por SNS no sirve: SES necesita usarla para publicar y esa llave no se puede compartir.
data "aws_iam_policy_document" "llave_rebotes" {
  #checkov:skip=CKV_AWS_109:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_111:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_356:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso

  statement {
    sid       = "LaCuentaAdministraLaLlave"
    actions   = ["kms:*"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${data.aws_caller_identity.this.account_id}:root"]
    }
  }

  statement {
    sid       = "SesCifraLoQuePublica"
    actions   = ["kms:Decrypt", "kms:GenerateDataKey"]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["ses.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }
  }
}

resource "aws_kms_key" "rebotes" {
  description             = "Cifra los avisos de rebotes y quejas de los correos del entorno ${var.entorno}."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave_rebotes.json

  tags = {
    Name = "${local.nombre}-rebotes"
  }
}

resource "aws_kms_alias" "rebotes" {
  name          = "alias/${local.nombre}-rebotes"
  target_key_id = aws_kms_key.rebotes.key_id
}

resource "aws_sns_topic" "rebotes" {
  name              = "${local.nombre}-rebotes"
  kms_master_key_id = aws_kms_key.rebotes.arn

  tags = {
    Name = "${local.nombre}-rebotes"
  }
}

data "aws_iam_policy_document" "tema_rebotes" {
  statement {
    sid       = "SoloSesPublicaLosRebotes"
    actions   = ["sns:Publish"]
    resources = [aws_sns_topic.rebotes.arn]

    principals {
      type        = "Service"
      identifiers = ["ses.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }

    condition {
      test     = "ArnEquals"
      variable = "aws:SourceArn"
      values   = [aws_sesv2_configuration_set.this.arn]
    }
  }
}

resource "aws_sns_topic_policy" "rebotes" {
  arn    = aws_sns_topic.rebotes.arn
  policy = data.aws_iam_policy_document.tema_rebotes.json
}

resource "aws_sesv2_configuration_set_event_destination" "rebotes" {
  configuration_set_name = aws_sesv2_configuration_set.this.configuration_set_name
  event_destination_name = "rebotes"

  event_destination {
    enabled              = true
    matching_event_types = ["BOUNCE", "COMPLAINT"]

    sns_destination {
      topic_arn = aws_sns_topic.rebotes.arn
    }
  }

  depends_on = [aws_sns_topic_policy.rebotes]
}
