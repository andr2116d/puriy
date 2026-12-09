data "aws_region" "this" {}

# La función solo lee lo que llega a originales/ y deja los tamaños en fotos/, que es lo que sirve
# CloudFront.
data "aws_iam_policy_document" "redimensionar" {
  statement {
    sid       = "LeerLasFotosOriginales"
    actions   = ["s3:GetObject"]
    resources = ["${aws_s3_bucket.this.arn}/${local.prefijo_originales}*"]
  }

  statement {
    sid       = "GuardarLosTamanios"
    actions   = ["s3:PutObject"]
    resources = ["${aws_s3_bucket.this.arn}/${local.prefijo_publico}*"]
  }

  statement {
    sid       = "UsarLaLlaveDeLasFotos"
    actions   = ["kms:Decrypt", "kms:GenerateDataKey"]
    resources = [aws_kms_key.this.arn]

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["s3.${data.aws_region.this.region}.amazonaws.com"]
    }
  }
}

# La API firma el enlace con su rol y el navegador sube con esa firma, así que el rol solo puede
# dejar originales: los tamaños publicados los escribe la función.
data "aws_iam_policy_document" "subida" {
  statement {
    sid       = "SubirOriginales"
    actions   = ["s3:PutObject"]
    resources = ["${aws_s3_bucket.this.arn}/${local.prefijo_originales}*"]
  }

  statement {
    sid       = "CifrarLoQueSube"
    actions   = ["kms:GenerateDataKey"]
    resources = [aws_kms_key.this.arn]

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["s3.${data.aws_region.this.region}.amazonaws.com"]
    }
  }
}

resource "aws_iam_role_policy" "subida" {
  count = var.rol_subida_name == null ? 0 : 1

  name   = "${local.nombre}-subida"
  role   = var.rol_subida_name
  policy = data.aws_iam_policy_document.subida.json
}
