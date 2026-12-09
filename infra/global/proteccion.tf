locals {
  # El WAF de CloudFront, su llave y sus logs viven en us-east-1, porque CloudFront no acepta un WAF de
  # otra región.
  arn_waf_cloudfront  = "arn:aws:wafv2:us-east-1:${var.cuenta_id}:global"
  arn_kms_cloudfront  = "arn:aws:kms:us-east-1:${var.cuenta_id}"
  arn_logs_cloudfront = "arn:aws:logs:us-east-1:${var.cuenta_id}"
}

data "aws_iam_policy_document" "lectura_proteccion" {
  statement {
    sid       = "LeerElWaf"
    actions   = ["wafv2:GetLoggingConfiguration", "wafv2:GetWebACL", "wafv2:ListTagsForResource"]
    resources = ["${local.arn_waf_cloudfront}/webacl/*"]
  }

  statement {
    sid       = "LeerLlavesDelWaf"
    actions   = ["kms:DescribeKey", "kms:GetKeyPolicy", "kms:GetKeyRotationStatus", "kms:ListResourceTags"]
    resources = ["${local.arn_kms_cloudfront}:key/*"]
  }

  statement {
    sid       = "LeerLogsDelWaf"
    actions   = ["logs:DescribeLogGroups", "logs:ListTagsForResource"]
    resources = ["${local.arn_logs_cloudfront}:log-group:*"]
  }
}

data "aws_iam_policy_document" "escritura_proteccion" {
  for_each = local.ramas_por_entorno

  statement {
    sid = "WafDelEntorno"
    actions = [
      "wafv2:CreateWebACL",
      "wafv2:DeleteLoggingConfiguration",
      "wafv2:DeleteWebACL",
      "wafv2:PutLoggingConfiguration",
      "wafv2:TagResource",
      "wafv2:UntagResource",
      "wafv2:UpdateWebACL",
    ]
    resources = ["${local.arn_waf_cloudfront}/webacl/${local.proyecto}-${each.key}-web/*"]
  }

  # Crear o cambiar el WAF también se autoriza sobre las reglas administradas de AWS que usa.
  statement {
    sid       = "ReglasAdministradasDeAws"
    actions   = ["wafv2:CreateWebACL", "wafv2:UpdateWebACL"]
    resources = ["${local.arn_waf_cloudfront}/managedruleset/*/*"]
  }

  # Al mandar sus registros a CloudWatch, WAF deja en Logs la política que le permite escribir; esas
  # acciones de Logs no se pueden limitar por recurso.
  #checkov:skip=CKV_AWS_356:las acciones de entrega de Logs no aceptan un recurso, AWS las exige sobre *
  statement {
    sid       = "EntregarRegistrosDelWaf"
    actions   = ["logs:CreateLogDelivery", "logs:DeleteLogDelivery", "logs:DescribeResourcePolicies", "logs:PutResourcePolicy"]
    resources = ["*"]
  }

  statement {
    sid = "LogsDelWaf"
    actions = [
      "logs:AssociateKmsKey",
      "logs:CreateLogGroup",
      "logs:DeleteLogGroup",
      "logs:DeleteRetentionPolicy",
      "logs:DisassociateKmsKey",
      "logs:PutRetentionPolicy",
      "logs:TagResource",
      "logs:UntagResource",
    ]
    resources = ["${local.arn_logs_cloudfront}:log-group:aws-waf-logs-${local.proyecto}-${each.key}*"]
  }

  # Crear una llave no se puede limitar por recurso, porque todavía no existe; sí por su etiqueta.
  statement {
    sid       = "CrearLlaveDelWafConSuEtiqueta"
    actions   = ["kms:CreateKey"]
    resources = ["*"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:RequestedRegion"
      values   = ["us-east-1"]
    }
  }

  # KMS revisa la etiqueta que la llave ya tiene, así solo se etiquetan las de este entorno o las
  # que no tienen ninguno, y no la llave de otro entorno.
  statement {
    sid       = "EtiquetarLlavesDelWafSinTocarLasDeOtros"
    actions   = ["kms:TagResource"]
    resources = ["*"]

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

    condition {
      test     = "StringEquals"
      variable = "aws:RequestedRegion"
      values   = ["us-east-1"]
    }
  }

  statement {
    sid = "LlaveDelWaf"
    actions = [
      "kms:CreateAlias",
      "kms:DeleteAlias",
      "kms:EnableKeyRotation",
      "kms:PutKeyPolicy",
      "kms:ScheduleKeyDeletion",
      "kms:TagResource",
      "kms:UntagResource",
      "kms:UpdateAlias",
      "kms:UpdateKeyDescription",
    ]
    resources = ["${local.arn_kms_cloudfront}:key/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid       = "AliasDelWaf"
    actions   = ["kms:CreateAlias", "kms:DeleteAlias", "kms:UpdateAlias"]
    resources = ["${local.arn_kms_cloudfront}:alias/${local.proyecto}-${each.key}-*"]
  }
}

resource "aws_iam_policy" "lectura_proteccion" {
  name        = "${local.proyecto}-github-leer-proteccion"
  description = "Lectura del WAF de CloudFront de todos los entornos, con su llave y sus logs, para el plan y para refrescar antes de desplegar."
  policy      = data.aws_iam_policy_document.lectura_proteccion.json

  tags = {
    Name = "${local.proyecto}-github-leer-proteccion"
  }
}

resource "aws_iam_policy" "escritura_proteccion" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-proteccion-${each.key}"
  description = "Crea, cambia y borra el WAF de CloudFront del entorno ${each.key}, con su llave y sus logs."
  policy      = data.aws_iam_policy_document.escritura_proteccion[each.key].json

  tags = {
    Name = "${local.proyecto}-github-proteccion-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "plan_lectura_proteccion" {
  role       = aws_iam_role.plan.name
  policy_arn = aws_iam_policy.lectura_proteccion.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_lectura_proteccion" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.lectura_proteccion.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_proteccion" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_proteccion[each.key].arn
}
