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
    sid       = "LogsCifraLosRegistrosDeLaFuncion"
    actions   = ["kms:Encrypt", "kms:Decrypt", "kms:ReEncrypt*", "kms:GenerateDataKey*", "kms:Describe*"]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["logs.${data.aws_region.this.region}.amazonaws.com"]
    }

    condition {
      test     = "ArnEquals"
      variable = "kms:EncryptionContext:aws:logs:arn"
      values   = ["arn:aws:logs:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:log-group:${local.grupo_logs}"]
    }
  }
}

resource "aws_kms_key" "this" {
  description             = "Cifra los logs, la cola de errores y las variables de entorno de ${local.nombre}."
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

# Lambda no pasa el ARN de la función al asumir su rol, así que el rol se limita a la cuenta; cada
# función tiene el suyo, sin compartirlo.
data "aws_iam_policy_document" "confianza" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }
  }
}

data "aws_iam_policy_document" "permisos" {
  #checkov:skip=CKV_AWS_356:X-Ray no acepta un recurso al recibir trazas, AWS lo exige sobre *
  statement {
    sid       = "EscribirLogs"
    actions   = ["logs:CreateLogStream", "logs:PutLogEvents"]
    resources = ["${aws_cloudwatch_log_group.this.arn}:*"]
  }

  statement {
    sid       = "DejarErroresEnSuCola"
    actions   = ["sqs:SendMessage"]
    resources = [aws_sqs_queue.errores.arn]
  }

  statement {
    sid       = "UsarSuLlave"
    actions   = ["kms:Decrypt", "kms:GenerateDataKey"]
    resources = [aws_kms_key.this.arn]
  }

  statement {
    sid       = "EnviarTrazas"
    actions   = ["xray:PutTelemetryRecords", "xray:PutTraceSegments"]
    resources = ["*"]
  }

  dynamic "statement" {
    for_each = var.permisos

    content {
      sid       = statement.value.sid
      actions   = statement.value.actions
      resources = statement.value.resources
    }
  }
}

resource "aws_iam_role" "this" {
  name               = local.nombre
  description        = "Lo asume la función ${local.nombre}."
  assume_role_policy = data.aws_iam_policy_document.confianza.json

  tags = {
    Name = local.nombre
  }
}

resource "aws_iam_role_policy" "this" {
  name   = "permisos-de-la-funcion"
  role   = aws_iam_role.this.id
  policy = data.aws_iam_policy_document.permisos.json
}
