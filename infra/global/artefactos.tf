data "aws_iam_policy_document" "llave_artefactos" {
  #checkov:skip=CKV_AWS_109:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_111:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_356:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso

  statement {
    sid       = "CuentaAdministraLaLlave"
    actions   = ["kms:*"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${var.cuenta_id}:root"]
    }
  }
}

resource "aws_kms_key" "artefactos" {
  description             = "Cifra los zips de las funciones de Puriy."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave_artefactos.json

  tags = {
    Name = local.bucket_artefactos
  }
}

resource "aws_kms_alias" "artefactos" {
  name          = "alias/${local.bucket_artefactos}"
  target_key_id = aws_kms_key.artefactos.key_id
}

# Un solo bucket para los tres entornos: el zip se compila una vez en dev y qa y prod despliegan
# exactamente el mismo, igual que la imagen de la API.
#trivy:ignore:AWS-0089 solo el pipeline sube y lee los zips, y IAM ya controla ese acceso
resource "aws_s3_bucket" "artefactos" {
  #checkov:skip=CKV_AWS_18:solo el pipeline sube y lee los zips, y IAM ya controla ese acceso
  #checkov:skip=CKV_AWS_144:un zip perdido se vuelve a compilar desde el mismo commit, así que no necesita copia en otra región
  #checkov:skip=CKV2_AWS_62:nada necesita reaccionar a un zip nuevo; el pipeline despliega la función después de subirlo
  bucket = local.bucket_artefactos

  tags = {
    Name = local.bucket_artefactos
  }

  lifecycle {
    prevent_destroy = true
  }
}

resource "aws_s3_bucket_versioning" "artefactos" {
  bucket = aws_s3_bucket.artefactos.id

  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "artefactos" {
  bucket = aws_s3_bucket.artefactos.id

  rule {
    bucket_key_enabled = true

    apply_server_side_encryption_by_default {
      sse_algorithm     = "aws:kms"
      kms_master_key_id = aws_kms_key.artefactos.arn
    }
  }
}

resource "aws_s3_bucket_public_access_block" "artefactos" {
  bucket                  = aws_s3_bucket.artefactos.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_ownership_controls" "artefactos" {
  bucket = aws_s3_bucket.artefactos.id

  rule {
    object_ownership = "BucketOwnerEnforced"
  }
}

resource "aws_s3_bucket_policy" "artefactos" {
  bucket = aws_s3_bucket.artefactos.id
  policy = data.aws_iam_policy_document.solo_tls["artefactos"].json
}

resource "aws_s3_bucket_lifecycle_configuration" "artefactos" {
  bucket = aws_s3_bucket.artefactos.id

  rule {
    id     = "borrar-versiones-viejas"
    status = "Enabled"

    filter {}

    noncurrent_version_expiration {
      noncurrent_days = 90
    }

    abort_incomplete_multipart_upload {
      days_after_initiation = 7
    }
  }
}
