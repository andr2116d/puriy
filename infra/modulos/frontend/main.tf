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
    sid       = "CloudFrontLeeLaWeb"
    actions   = ["kms:Decrypt"]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["cloudfront.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "AWS:SourceArn"
      values   = [aws_cloudfront_distribution.this.arn]
    }
  }
}

resource "aws_kms_key" "this" {
  description             = "Cifra los archivos de la web de ${local.nombre}."
  enable_key_rotation     = true
  deletion_window_in_days = 30

  tags = {
    Name = "${local.nombre}-web"
  }
}

# La política va aparte porque nombra a la distribución, que se crea después de la llave.
resource "aws_kms_key_policy" "this" {
  key_id = aws_kms_key.this.id
  policy = data.aws_iam_policy_document.llave.json
}

resource "aws_kms_alias" "this" {
  name          = "alias/${local.nombre}-web"
  target_key_id = aws_kms_key.this.key_id
}

# El nombre de un bucket es único en todo AWS; con la cuenta al final no choca con el de nadie.
#trivy:ignore:AWS-0089 cada pedido a la web ya queda en los registros del WAF de CloudFront, la única entrada al bucket
resource "aws_s3_bucket" "this" {
  #checkov:skip=CKV_AWS_18:cada pedido a la web ya queda en los registros del WAF de CloudFront, la única entrada al bucket
  #checkov:skip=CKV_AWS_144:la web se vuelve a construir y subir desde el repo; no hace falta una copia en otra región
  #checkov:skip=CKV2_AWS_62:nada necesita reaccionar cuando cambia un archivo de la web
  bucket        = "${local.nombre}-web-${data.aws_caller_identity.this.account_id}"
  force_destroy = !var.proteccion_borrado_habilitada

  tags = {
    Name = "${local.nombre}-web"
  }
}

resource "aws_s3_bucket_public_access_block" "this" {
  bucket                  = aws_s3_bucket.this.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_ownership_controls" "this" {
  bucket = aws_s3_bucket.this.id

  rule {
    object_ownership = "BucketOwnerEnforced"
  }
}

resource "aws_s3_bucket_versioning" "this" {
  bucket = aws_s3_bucket.this.id

  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "this" {
  bucket = aws_s3_bucket.this.id

  rule {
    bucket_key_enabled = true

    apply_server_side_encryption_by_default {
      sse_algorithm     = "aws:kms"
      kms_master_key_id = aws_kms_key.this.arn
    }
  }
}

resource "aws_s3_bucket_lifecycle_configuration" "this" {
  bucket = aws_s3_bucket.this.id

  rule {
    id     = "borrar-versiones-viejas"
    status = "Enabled"

    filter {}

    noncurrent_version_expiration {
      noncurrent_days = var.retencion_versiones_dias
    }

    abort_incomplete_multipart_upload {
      days_after_initiation = 7
    }
  }

  depends_on = [aws_s3_bucket_versioning.this]
}

data "aws_iam_policy_document" "bucket" {
  statement {
    sid       = "CloudFrontLeeLaWeb"
    actions   = ["s3:GetObject"]
    resources = ["${aws_s3_bucket.this.arn}/*"]

    principals {
      type        = "Service"
      identifiers = ["cloudfront.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "AWS:SourceArn"
      values   = [aws_cloudfront_distribution.this.arn]
    }
  }

  statement {
    sid       = "SoloConTls"
    effect    = "Deny"
    actions   = ["s3:*"]
    resources = [aws_s3_bucket.this.arn, "${aws_s3_bucket.this.arn}/*"]

    principals {
      type        = "*"
      identifiers = ["*"]
    }

    condition {
      test     = "Bool"
      variable = "aws:SecureTransport"
      values   = ["false"]
    }
  }
}

resource "aws_s3_bucket_policy" "this" {
  bucket = aws_s3_bucket.this.id
  policy = data.aws_iam_policy_document.bucket.json

  depends_on = [aws_s3_bucket_public_access_block.this]
}

resource "aws_s3_object" "configuracion" {
  bucket        = aws_s3_bucket.this.id
  key           = "config.json"
  content_type  = "application/json"
  cache_control = "no-store"
  content = jsonencode(merge(
    {
      cognito = {
        region           = var.configuracion.cognito.region
        clientePasajeros = var.configuracion.cognito.cliente_pasajeros
        clientePersonal  = var.configuracion.cognito.cliente_personal
      }
    },
    # Se recorre en lugar de usar un condicional, que exigiría dos objetos de la misma forma.
    { for tiempo_real in var.configuracion.tiempo_real[*] : "tiempoReal" => {
      host = tiempo_real.host
      url  = "wss://${tiempo_real.dominio}/event/realtime"
    } },
    { for desafio in var.configuracion.desafio[*] : "desafio" => { url = desafio.url } },
  ))

  depends_on = [aws_s3_bucket_server_side_encryption_configuration.this]
}
