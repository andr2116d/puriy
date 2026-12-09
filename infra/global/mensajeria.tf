locals {
  arn_sns = "arn:aws:sns:${var.region}:${var.cuenta_id}"
}

data "aws_iam_policy_document" "lectura_mensajeria" {
  statement {
    sid       = "LeerLosTemas"
    actions   = ["sns:GetDataProtectionPolicy", "sns:GetSubscriptionAttributes", "sns:GetTopicAttributes", "sns:ListSubscriptionsByTopic", "sns:ListTagsForResource"]
    resources = ["${local.arn_sns}:${local.proyecto}-*"]
  }
}

data "aws_iam_policy_document" "escritura_mensajeria" {
  for_each = local.ramas_por_entorno

  statement {
    sid       = "TemasDelEntorno"
    actions   = ["sns:CreateTopic", "sns:DeleteTopic", "sns:SetSubscriptionAttributes", "sns:SetTopicAttributes", "sns:TagResource", "sns:Unsubscribe", "sns:UntagResource"]
    resources = ["${local.arn_sns}:${local.proyecto}-${each.key}-*"]
  }

  # A un tema del entorno solo se suscriben colas del mismo entorno.
  statement {
    sid       = "SuscribirColasDelEntorno"
    actions   = ["sns:Subscribe"]
    resources = ["${local.arn_sns}:${local.proyecto}-${each.key}-*"]

    condition {
      test     = "StringLike"
      variable = "sns:Endpoint"
      values   = ["${local.arn_sqs}:${local.proyecto}-${each.key}-*"]
    }

    # Sin el protocolo, el mismo texto podría valer como destino de otro tipo de suscripción.
    condition {
      test     = "StringEquals"
      variable = "sns:Protocol"
      values   = ["sqs"]
    }
  }
}

resource "aws_iam_policy" "lectura_mensajeria" {
  name        = "${local.proyecto}-github-leer-mensajeria"
  description = "Lectura de los temas de eventos de todos los entornos, para el plan y para refrescar antes de desplegar."
  policy      = data.aws_iam_policy_document.lectura_mensajeria.json

  tags = {
    Name = "${local.proyecto}-github-leer-mensajeria"
  }
}

resource "aws_iam_policy" "escritura_mensajeria" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-mensajeria-${each.key}"
  description = "Crea, cambia y borra los temas de eventos del entorno ${each.key} y les suscribe sus colas."
  policy      = data.aws_iam_policy_document.escritura_mensajeria[each.key].json

  tags = {
    Name = "${local.proyecto}-github-mensajeria-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "plan_lectura_mensajeria" {
  role       = aws_iam_role.plan.name
  policy_arn = aws_iam_policy.lectura_mensajeria.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_lectura_mensajeria" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.lectura_mensajeria.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_mensajeria" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_mensajeria[each.key].arn
}
