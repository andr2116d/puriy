locals {
  arn_cloudfront = "arn:aws:cloudfront::${var.cuenta_id}"
}

data "aws_iam_policy_document" "lectura_medios" {
  statement {
    sid = "LeerLosBucketsDeFotos"
    actions = [
      "s3:GetAccelerateConfiguration",
      "s3:GetBucketAcl",
      "s3:GetBucketCORS",
      "s3:GetBucketLogging",
      "s3:GetBucketNotification",
      "s3:GetBucketObjectLockConfiguration",
      "s3:GetBucketOwnershipControls",
      "s3:GetBucketPolicy",
      "s3:GetBucketPublicAccessBlock",
      "s3:GetBucketRequestPayment",
      "s3:GetBucketTagging",
      "s3:GetBucketVersioning",
      "s3:GetBucketWebsite",
      "s3:GetEncryptionConfiguration",
      "s3:GetLifecycleConfiguration",
      "s3:GetReplicationConfiguration",
      "s3:ListBucket",
    ]
    resources = [for entorno in keys(local.ramas_por_entorno) : "arn:aws:s3:::${local.proyecto}-${entorno}-medios"]
  }

  statement {
    sid       = "LeerLasDistribuciones"
    actions   = ["cloudfront:GetDistribution", "cloudfront:GetDistributionConfig", "cloudfront:ListTagsForResource"]
    resources = ["${local.arn_cloudfront}:distribution/*"]
  }

  statement {
    sid       = "LeerLoQueUsaLaDistribucion"
    actions   = ["cloudfront:GetOriginAccessControl", "cloudfront:GetResponseHeadersPolicy"]
    resources = ["${local.arn_cloudfront}:origin-access-control/*", "${local.arn_cloudfront}:response-headers-policy/*"]
  }
}

data "aws_iam_policy_document" "escritura_medios" {
  #checkov:skip=CKV_AWS_356:crear una distribución, un control de acceso o una política de cabeceras no acepta un recurso
  #checkov:skip=CKV_AWS_111:crear un control de acceso o una política de cabeceras no acepta un recurso ni etiquetas, y ninguno guarda datos
  for_each = local.ramas_por_entorno

  statement {
    sid = "BucketDeFotosDelEntorno"
    actions = [
      "s3:CreateBucket",
      "s3:DeleteBucket",
      "s3:DeleteBucketPolicy",
      "s3:PutBucketCORS",
      "s3:PutBucketNotification",
      "s3:PutBucketOwnershipControls",
      "s3:PutBucketPolicy",
      "s3:PutBucketPublicAccessBlock",
      "s3:PutBucketTagging",
      "s3:PutBucketVersioning",
      "s3:PutEncryptionConfiguration",
      "s3:PutLifecycleConfiguration",
    ]
    resources = ["arn:aws:s3:::${local.proyecto}-${each.key}-medios"]
  }

  # El ID de una distribución lo inventa AWS y no lleva el nombre del entorno; por eso se crea con
  # su etiqueta y después solo se cambia la que tiene la etiqueta del entorno. Etiquetar sin
  # etiqueta previa vale solo para la distribución que nace, así dev no puede adueñarse de la de prod.
  statement {
    sid       = "CrearDistribucionesConSuEtiqueta"
    actions   = ["cloudfront:CreateDistribution", "cloudfront:TagResource"]
    resources = ["*"]

    condition {
      test     = "Null"
      variable = "aws:ResourceTag/Entorno"
      values   = ["true"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid = "DistribucionesDelEntorno"
    actions = [
      "cloudfront:DeleteDistribution",
      "cloudfront:TagResource",
      "cloudfront:UntagResource",
      "cloudfront:UpdateDistribution",
    ]
    resources = ["${local.arn_cloudfront}:distribution/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }

  # CloudFront no acepta etiquetas ni nombres en el ARN del control de acceso ni de la política de
  # cabeceras, así que solo se pueden limitar a la cuenta. Ninguno guarda datos: solo dicen cómo
  # firmar los pedidos a S3 y qué cabeceras agregar.
  statement {
    sid       = "CrearPiezasDeLaDistribucion"
    actions   = ["cloudfront:CreateOriginAccessControl", "cloudfront:CreateResponseHeadersPolicy"]
    resources = ["*"]
  }

  statement {
    sid = "CambiarPiezasDeLaDistribucion"
    actions = [
      "cloudfront:DeleteOriginAccessControl",
      "cloudfront:DeleteResponseHeadersPolicy",
      "cloudfront:UpdateOriginAccessControl",
      "cloudfront:UpdateResponseHeadersPolicy",
    ]
    resources = ["${local.arn_cloudfront}:origin-access-control/*", "${local.arn_cloudfront}:response-headers-policy/*"]
  }
}

resource "aws_iam_policy" "lectura_medios" {
  name        = "${local.proyecto}-github-leer-medios"
  description = "Lectura de los buckets de fotos y sus distribuciones de todos los entornos, para el plan y para refrescar antes de desplegar."
  policy      = data.aws_iam_policy_document.lectura_medios.json

  tags = {
    Name = "${local.proyecto}-github-leer-medios"
  }
}

resource "aws_iam_policy" "escritura_medios" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-medios-${each.key}"
  description = "Crea, cambia y borra el bucket de fotos del entorno ${each.key} y la distribución de CloudFront que las sirve."
  policy      = data.aws_iam_policy_document.escritura_medios[each.key].json

  tags = {
    Name = "${local.proyecto}-github-medios-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "plan_lectura_medios" {
  role       = aws_iam_role.plan.name
  policy_arn = aws_iam_policy.lectura_medios.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_lectura_medios" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.lectura_medios.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_medios" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_medios[each.key].arn
}
