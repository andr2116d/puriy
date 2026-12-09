locals {
  arn_appsync = "arn:aws:appsync:${var.region}:${var.cuenta_id}:apis"
}

# Las API de AppSync Events llevan un ID que inventa AWS, sin el nombre del entorno, así que se
# limitan por la etiqueta: se crean con la del entorno y solo se cambian si la tienen.
data "aws_iam_policy_document" "lectura_tiempo_real" {
  statement {
    sid = "LeerElTiempoReal"
    actions = [
      "appsync:GetApi",
      "appsync:GetChannelNamespace",
      "appsync:ListChannelNamespaces",
      "appsync:ListTagsForResource",
    ]
    resources = ["${local.arn_appsync}/*"]
  }
}

#trivy:ignore:AWS-0342 solo se pasan los roles del entorno, y solo a AppSync
data "aws_iam_policy_document" "escritura_tiempo_real" {
  for_each = local.ramas_por_entorno

  #checkov:skip=CKV_AWS_356:crear una API de AppSync no acepta un recurso, porque todavía no existe; se limita por la etiqueta del entorno
  statement {
    sid       = "CrearApisConSuEtiqueta"
    actions   = ["appsync:CreateApi"]
    resources = ["*"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid       = "CrearCanalesConSuEtiqueta"
    actions   = ["appsync:CreateChannelNamespace"]
    resources = ["${local.arn_appsync}/*/channelNamespace/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  # Etiquetar al crear se pide sobre la API o el canal; solo vale para los del entorno o los que
  # todavía no tienen etiqueta, así dev no le pone su etiqueta a una API de prod.
  statement {
    sid       = "EtiquetarSinTocarLasDeOtros"
    actions   = ["appsync:TagResource"]
    resources = ["${local.arn_appsync}/*"]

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
    sid = "TiempoRealDelEntorno"
    actions = [
      "appsync:DeleteApi",
      "appsync:DeleteChannelNamespace",
      "appsync:UntagResource",
      "appsync:UpdateApi",
      "appsync:UpdateChannelNamespace",
    ]
    resources = ["${local.arn_appsync}/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid       = "PasarRolesAlTiempoReal"
    actions   = ["iam:PassRole"]
    resources = ["${local.arn_iam}:role/${local.proyecto}-${each.key}-*"]

    condition {
      test     = "StringEquals"
      variable = "iam:PassedToService"
      values   = ["appsync.amazonaws.com"]
    }
  }
}

resource "aws_iam_policy" "escritura_tiempo_real" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-tiempo-real-${each.key}"
  description = "Crea, cambia y borra las API de AppSync Events del entorno ${each.key}, solo con su etiqueta."
  policy      = data.aws_iam_policy_document.escritura_tiempo_real[each.key].json

  tags = {
    Name = "${local.proyecto}-github-tiempo-real-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_tiempo_real" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_tiempo_real[each.key].arn
}
