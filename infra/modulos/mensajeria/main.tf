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

  statement {
    sid       = "SnsEntregaLosEventos"
    actions   = ["kms:Decrypt", "kms:GenerateDataKey*"]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["sns.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }
  }
}

resource "aws_kms_key" "this" {
  description             = "Cifra los eventos del tema ${var.tema} de ${local.nombre}."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave.json

  tags = {
    Name = "${local.nombre}-${var.tema}"
  }
}

resource "aws_kms_alias" "this" {
  name          = "alias/${local.nombre}-${var.tema}"
  target_key_id = aws_kms_key.this.key_id
}

# FIFO: los eventos de una misma compra llegan en orden. El outbox manda el ID de cada evento como
# deduplicación, así un evento repetido por un reintento se descarta y dos eventos distintos con el
# mismo contenido no.
resource "aws_sns_topic" "this" {
  name                        = "${local.nombre}-${var.tema}.fifo"
  fifo_topic                  = true
  content_based_deduplication = false
  kms_master_key_id           = aws_kms_key.this.arn

  tags = {
    Name = "${local.nombre}-${var.tema}"
  }
}

resource "aws_sqs_queue" "errores" {
  for_each = var.colas

  name                      = "${local.nombre}-${each.key}-errores.fifo"
  fifo_queue                = true
  message_retention_seconds = 1209600
  sqs_managed_sse_enabled   = true

  tags = {
    Name = "${local.nombre}-${each.key}-errores"
  }
}

# Escalar por grupo de mensajes deja que una compra lenta no frene a las demás.
resource "aws_sqs_queue" "cola" {
  for_each = var.colas

  name                       = "${local.nombre}-${each.key}.fifo"
  fifo_queue                 = true
  deduplication_scope        = "messageGroup"
  fifo_throughput_limit      = "perMessageGroupId"
  visibility_timeout_seconds = each.value.visibilidad_segundos
  message_retention_seconds  = 345600
  sqs_managed_sse_enabled    = true
  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.errores[each.key].arn
    maxReceiveCount     = each.value.intentos_maximos
  })

  tags = {
    Name = "${local.nombre}-${each.key}"
  }
}

resource "aws_sqs_queue_redrive_allow_policy" "errores" {
  for_each = var.colas

  queue_url = aws_sqs_queue.errores[each.key].id
  redrive_allow_policy = jsonencode({
    redrivePermission = "byQueue"
    sourceQueueArns   = [aws_sqs_queue.cola[each.key].arn]
  })
}

data "aws_iam_policy_document" "cola" {
  for_each = var.colas

  statement {
    sid       = "SoloSuTemaEscribe"
    actions   = ["sqs:SendMessage"]
    resources = [aws_sqs_queue.cola[each.key].arn]

    principals {
      type        = "Service"
      identifiers = ["sns.amazonaws.com"]
    }

    condition {
      test     = "ArnEquals"
      variable = "aws:SourceArn"
      values   = [aws_sns_topic.this.arn]
    }
  }
}

resource "aws_sqs_queue_policy" "cola" {
  for_each = var.colas

  queue_url = aws_sqs_queue.cola[each.key].id
  policy    = data.aws_iam_policy_document.cola[each.key].json
}

resource "aws_sns_topic_subscription" "cola" {
  for_each = var.colas

  topic_arn            = aws_sns_topic.this.arn
  protocol             = "sqs"
  endpoint             = aws_sqs_queue.cola[each.key].arn
  raw_message_delivery = true
  filter_policy        = length(each.value.tipos_evento) > 0 ? jsonencode({ tipo = each.value.tipos_evento }) : null

  depends_on = [aws_sqs_queue_policy.cola]
}
