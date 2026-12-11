locals {
  nombre = "${var.proyecto}-${var.entorno}-medios"
  # Las fotos llegan a originales/ y la función deja sus tamaños en fotos/, lo único que se publica.
  prefijo_originales = "originales/"
  prefijo_publico    = "fotos/"
}

data "aws_caller_identity" "this" {}

#trivy:ignore:AWS-0089 son fotos de los buses, sin datos de personas, y CloudFront ya pasa por el WAF que registra los pedidos
resource "aws_s3_bucket" "this" {
  #checkov:skip=CKV_AWS_18:son fotos de los buses, sin datos de personas, y CloudFront ya pasa por el WAF que registra los pedidos
  #checkov:skip=CKV_AWS_144:una foto perdida se vuelve a subir; la copia en otra región llega con el plan de respaldo
  # El nombre de un bucket es único en todo AWS; la cuenta evita chocar con el de otra persona.
  bucket        = "${local.nombre}-${data.aws_caller_identity.this.account_id}"
  force_destroy = !var.proteccion_borrado_habilitada

  tags = {
    Name = local.nombre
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

resource "aws_s3_bucket_cors_configuration" "this" {
  bucket = aws_s3_bucket.this.id

  cors_rule {
    allowed_methods = ["PUT"]
    allowed_origins = var.origenes_permitidos
    allowed_headers = ["content-type"]
    max_age_seconds = 3600
  }
}

resource "aws_s3_bucket_lifecycle_configuration" "this" {
  bucket = aws_s3_bucket.this.id

  rule {
    id     = "borrar-versiones-viejas"
    status = "Enabled"

    filter {}

    noncurrent_version_expiration {
      noncurrent_days = 30
    }

    abort_incomplete_multipart_upload {
      days_after_initiation = 1
    }
  }
}

resource "aws_lambda_permission" "s3" {
  statement_id   = "DispararDesdeElBucketDeMedios"
  action         = "lambda:InvokeFunction"
  function_name  = var.funcion_redimensionar_arn
  principal      = "s3.amazonaws.com"
  source_arn     = aws_s3_bucket.this.arn
  source_account = data.aws_caller_identity.this.account_id
}

resource "aws_s3_bucket_notification" "this" {
  bucket = aws_s3_bucket.this.id

  lambda_function {
    lambda_function_arn = var.funcion_redimensionar_arn
    events              = ["s3:ObjectCreated:*"]
    filter_prefix       = local.prefijo_originales
  }

  depends_on = [aws_lambda_permission.s3]
}
