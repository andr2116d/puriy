locals {
  nombre = "${var.proyecto}-${var.entorno}-documentos"
}

data "aws_caller_identity" "this" {}

#trivy:ignore:AWS-0089 solo la Lambda de comprobantes escribe y nadie lee todavía; el registro de accesos llega con la historia que los descarga
resource "aws_s3_bucket" "this" {
  #checkov:skip=CKV_AWS_18:solo la Lambda de comprobantes escribe y nadie lee todavía; el registro de accesos llega con la historia que los descarga
  #checkov:skip=CKV_AWS_144:la copia en otra región llega con el plan de respaldo
  #checkov:skip=CKV2_AWS_62:nadie reacciona a un archivo nuevo: la Lambda que lo sube ya marca el comprobante como emitido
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

# Un reintento vuelve a subir los mismos archivos: la versión anterior se guarda un tiempo y se borra.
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
