locals {
  arn_cloudfront = "arn:aws:cloudfront::${var.cuenta_id}"
  arn_acm_global = "arn:aws:acm:us-east-1:${var.cuenta_id}"
}

data "aws_iam_policy_document" "lectura_frontend" {
  #checkov:skip=CKV_AWS_356:listar las políticas de caché y de origen, y describir instancias y regiones para el origen privado, no aceptan un recurso
  statement {
    sid = "LeerElBucketDeLaWeb"
    actions = [
      "s3:GetAccelerateConfiguration",
      "s3:GetBucketAcl",
      "s3:GetBucketCORS",
      "s3:GetBucketLocation",
      "s3:GetBucketLogging",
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
      "s3:ListBucketVersions",
    ]
    resources = ["arn:aws:s3:::${local.proyecto}-*-web-${var.cuenta_id}"]
  }

  statement {
    sid       = "LeerLosArchivosDeLaWeb"
    actions   = ["s3:GetObject", "s3:GetObjectTagging"]
    resources = ["arn:aws:s3:::${local.proyecto}-*-web-${var.cuenta_id}/*"]
  }

  # Las distribuciones, los orígenes y las políticas de CloudFront llevan un ID que inventa AWS, sin
  # el nombre del entorno, y no aceptan condiciones por etiqueta.
  statement {
    sid = "LeerCloudFront"
    actions = [
      "cloudfront:DescribeFunction",
      "cloudfront:GetCachePolicy",
      "cloudfront:GetDistribution",
      "cloudfront:GetDistributionConfig",
      "cloudfront:GetFunction",
      "cloudfront:GetInvalidation",
      "cloudfront:GetOriginAccessControl",
      "cloudfront:GetOriginRequestPolicy",
      "cloudfront:GetResponseHeadersPolicy",
      "cloudfront:GetVpcOrigin",
      "cloudfront:ListTagsForResource",
    ]
    resources = [
      "${local.arn_cloudfront}:cache-policy/*",
      "${local.arn_cloudfront}:distribution/*",
      "${local.arn_cloudfront}:function/${local.proyecto}-*",
      "${local.arn_cloudfront}:origin-access-control/*",
      "${local.arn_cloudfront}:origin-request-policy/*",
      "${local.arn_cloudfront}:response-headers-policy/*",
      "${local.arn_cloudfront}:vpcorigin/*",
    ]
  }

  # AWS no deja limitar por recurso las acciones de esta declaración: o se dan sobre todo o no se dan.
  statement {
    sid = "LeerLoQueNoSeLimitaPorRecurso"
    actions = [
      "cloudfront:ListCachePolicies",
      "cloudfront:ListOriginRequestPolicies",
      "ec2:DescribeInstances",
      "ec2:DescribeRegions",
    ]
    resources = ["*"]
  }

  statement {
    sid       = "LeerLosCertificadosDeLaWeb"
    actions   = ["acm:DescribeCertificate", "acm:ListTagsForCertificate"]
    resources = ["${local.arn_acm_global}:certificate/*"]
  }
}

data "aws_iam_policy_document" "escritura_frontend" {
  for_each = local.ramas_por_entorno

  statement {
    sid = "S3BucketDeLaWebDelEntorno"
    actions = [
      "s3:CreateBucket",
      "s3:DeleteBucket",
      "s3:DeleteBucketPolicy",
      "s3:PutBucketOwnershipControls",
      "s3:PutBucketPolicy",
      "s3:PutBucketPublicAccessBlock",
      "s3:PutBucketTagging",
      "s3:PutBucketVersioning",
      "s3:PutEncryptionConfiguration",
      "s3:PutLifecycleConfiguration",
    ]
    resources = ["arn:aws:s3:::${local.proyecto}-${each.key}-web-${var.cuenta_id}"]
  }

  # Terraform escribe config.json con las etiquetas del entorno y el pipeline sube cada versión de
  # la web. Como el bucket guarda versiones, borrar el entorno elimina cada una.
  statement {
    sid       = "S3ArchivosDeLaWebDelEntorno"
    actions   = ["s3:DeleteObject", "s3:DeleteObjectVersion", "s3:PutObject", "s3:PutObjectTagging"]
    resources = ["arn:aws:s3:::${local.proyecto}-${each.key}-web-${var.cuenta_id}/*"]
  }

  statement {
    sid       = "CifrarLosArchivosDeLaWeb"
    actions   = ["kms:Decrypt", "kms:GenerateDataKey"]
    resources = ["${local.arn_kms}:key/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["s3.${var.region}.amazonaws.com"]
    }
  }

  # Crear no se puede limitar por recurso, porque todavía no existe; donde AWS lo permite, se limita
  # por la etiqueta del entorno.
  #checkov:skip=CKV_AWS_356:crear una distribución, un origen privado, un OAC, una función o una política de cabeceras no acepta un recurso
  #checkov:skip=CKV_AWS_111:crear un OAC o una política de cabeceras no acepta un recurso ni etiquetas, así que AWS no da cómo limitarlo
  statement {
    sid       = "CloudFrontCrearConSuEtiqueta"
    actions   = ["cloudfront:CreateDistribution", "cloudfront:CreateFunction", "cloudfront:CreateVpcOrigin"]
    resources = ["*"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid       = "CloudFrontCrearSinEtiquetas"
    actions   = ["cloudfront:CreateOriginAccessControl", "cloudfront:CreateResponseHeadersPolicy"]
    resources = ["*"]
  }

  # CloudFront no acepta condiciones por etiqueta ni lleva el nombre del entorno en el ARN de una
  # distribución, un origen privado, un OAC o una política de cabeceras. En una sola cuenta no se
  # puede impedir que un entorno cambie lo de otro; la rama de cada rol es lo que protege a prod.
  statement {
    sid = "CloudFrontCambiarLaWeb"
    actions = [
      "cloudfront:CreateInvalidation",
      "cloudfront:DeleteDistribution",
      "cloudfront:DeleteOriginAccessControl",
      "cloudfront:DeleteResponseHeadersPolicy",
      "cloudfront:DeleteVpcOrigin",
      "cloudfront:TagResource",
      "cloudfront:UntagResource",
      "cloudfront:UpdateDistribution",
      "cloudfront:UpdateOriginAccessControl",
      "cloudfront:UpdateResponseHeadersPolicy",
      "cloudfront:UpdateVpcOrigin",
    ]
    resources = [
      "${local.arn_cloudfront}:distribution/*",
      "${local.arn_cloudfront}:origin-access-control/*",
      "${local.arn_cloudfront}:response-headers-policy/*",
      "${local.arn_cloudfront}:vpcorigin/*",
    ]
  }

  statement {
    sid       = "CloudFrontFuncionesDelEntorno"
    actions   = ["cloudfront:DeleteFunction", "cloudfront:PublishFunction", "cloudfront:TagResource", "cloudfront:UpdateFunction"]
    resources = ["${local.arn_cloudfront}:function/${local.proyecto}-${each.key}-*"]
  }

  # Pedir el certificado ya lo permite la política de la API, limitado a los nombres del entorno.
  statement {
    sid       = "EtiquetarLosCertificadosDeLaWeb"
    actions   = ["acm:AddTagsToCertificate"]
    resources = ["${local.arn_acm_global}:certificate/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }

    condition {
      test     = "StringEqualsIfExists"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid       = "CertificadosDeLaWebDelEntorno"
    actions   = ["acm:DeleteCertificate", "acm:RemoveTagsFromCertificate"]
    resources = ["${local.arn_acm_global}:certificate/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }
}

resource "aws_iam_policy" "lectura_frontend" {
  name        = "${local.proyecto}-github-leer-frontend"
  description = "Lectura de la web de todos los entornos: el bucket, CloudFront y sus certificados."
  policy      = data.aws_iam_policy_document.lectura_frontend.json

  tags = {
    Name = "${local.proyecto}-github-leer-frontend"
  }
}

resource "aws_iam_policy" "escritura_frontend" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-frontend-${each.key}"
  description = "Crea y cambia la web del entorno ${each.key}, la sube e invalida la caché de CloudFront."
  policy      = data.aws_iam_policy_document.escritura_frontend[each.key].json

  tags = {
    Name = "${local.proyecto}-github-frontend-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "plan_lectura_frontend" {
  role       = aws_iam_role.plan.name
  policy_arn = aws_iam_policy.lectura_frontend.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_lectura_frontend" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.lectura_frontend.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_frontend" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_frontend[each.key].arn
}
