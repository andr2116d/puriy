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

  # La API firma los enlaces de descarga con su rol, así que quien baja un archivo descifra con ese
  # permiso, y solo a través de S3.
  dynamic "statement" {
    for_each = var.rol_api_arn == null ? [] : [var.rol_api_arn]

    content {
      sid       = "LaApiDescifraLoQueSeDescarga"
      actions   = ["kms:Decrypt"]
      resources = ["*"]

      principals {
        type        = "AWS"
        identifiers = [statement.value]
      }

      condition {
        test     = "StringEquals"
        variable = "kms:ViaService"
        values   = ["s3.${data.aws_region.this.region}.amazonaws.com"]
      }
    }
  }
}

resource "aws_kms_key" "this" {
  description             = "Cifra los comprobantes y la credencial del proveedor de ${local.nombre}."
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

data "aws_iam_policy_document" "bucket" {
  statement {
    sid       = "SoloConexionesCifradas"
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

  statement {
    sid       = "SoloTLSModerno"
    effect    = "Deny"
    actions   = ["s3:*"]
    resources = [aws_s3_bucket.this.arn, "${aws_s3_bucket.this.arn}/*"]

    principals {
      type        = "*"
      identifiers = ["*"]
    }

    condition {
      test     = "NumericLessThan"
      variable = "s3:TlsVersion"
      values   = ["1.2"]
    }
  }

  # Los enlaces de descarga sirven solo para el PDF del boleto y el del comprobante: el XML firmado y
  # la constancia de SUNAT no salen del bucket.
  dynamic "statement" {
    for_each = var.rol_api_arn == null ? [] : [var.rol_api_arn]

    content {
      sid       = "LaApiFirmaLasDescargas"
      actions   = ["s3:GetObject"]
      resources = ["${aws_s3_bucket.this.arn}/${local.prefijo_boletos}*", "${aws_s3_bucket.this.arn}/${local.prefijo_ventas}*.pdf"]

      principals {
        type        = "AWS"
        identifiers = [statement.value]
      }
    }
  }
}

resource "aws_s3_bucket_policy" "this" {
  bucket = aws_s3_bucket.this.id
  policy = data.aws_iam_policy_document.bucket.json

  depends_on = [aws_s3_bucket_public_access_block.this]
}
