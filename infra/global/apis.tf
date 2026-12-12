locals {
  arn_apigateway   = "arn:aws:apigateway:${var.region}::"
  arn_waf_regional = "arn:aws:wafv2:${var.region}:${var.cuenta_id}:regional"
}

# API Gateway escribe los logs de acceso de cada API con un rol de la cuenta, uno solo por región.
# La cuenta no tenía ninguno en São Paulo, así que Puriy lo crea y lo cuida. La confianza no lleva la
# condición de la cuenta de origen porque API Gateway comprueba el rol sin mandarla y lo rechaza; el
# rol igual solo escribe en los grupos de logs de API Gateway y de Puriy.
data "aws_iam_policy_document" "confianza_api_gateway_logs" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["apigateway.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "api_gateway_logs" {
  name               = "${local.proyecto}-api-gateway-logs"
  description        = "Rol con el que API Gateway escribe en CloudWatch los logs de las APIs de la cuenta."
  assume_role_policy = data.aws_iam_policy_document.confianza_api_gateway_logs.json

  tags = {
    Name = "${local.proyecto}-api-gateway-logs"
  }
}

# API Gateway solo acepta el rol si puede escribir en cualquier grupo de logs: lo comprueba contra *
# al guardarlo en la cuenta, y con los grupos acotados lo rechaza. Igual solo son acciones de logs.
data "aws_iam_policy_document" "api_gateway_logs" {
  #checkov:skip=CKV_AWS_356:API Gateway rechaza el rol de la cuenta si sus permisos de logs no valen sobre *
  #checkov:skip=CKV_AWS_111:API Gateway rechaza el rol de la cuenta si sus permisos de logs no valen sobre *
  statement {
    sid = "EscribirLosLogsDeLasApis"
    actions = [
      "logs:CreateLogGroup",
      "logs:CreateLogStream",
      "logs:DescribeLogGroups",
      "logs:DescribeLogStreams",
      "logs:FilterLogEvents",
      "logs:GetLogEvents",
      "logs:PutLogEvents",
    ]
    resources = ["*"]
  }
}

resource "aws_iam_role_policy" "api_gateway_logs" {
  name   = "escribir-logs-de-las-apis"
  role   = aws_iam_role.api_gateway_logs.id
  policy = data.aws_iam_policy_document.api_gateway_logs.json
}

resource "aws_api_gateway_account" "this" {
  cloudwatch_role_arn = aws_iam_role.api_gateway_logs.arn

  depends_on = [aws_iam_role_policy.api_gateway_logs]
}

data "aws_iam_policy_document" "lectura_apis" {
  statement {
    sid       = "LeerLasApis"
    actions   = ["apigateway:GET"]
    resources = ["${local.arn_apigateway}/restapis", "${local.arn_apigateway}/restapis/*", "${local.arn_apigateway}/tags/*"]
  }

  statement {
    sid       = "LeerElWafRegional"
    actions   = ["wafv2:GetWebACL", "wafv2:GetWebACLForResource", "wafv2:ListTagsForResource"]
    resources = ["${local.arn_waf_regional}/webacl/*", "${local.arn_apigateway}/restapis/*/stages/*"]
  }
}

data "aws_iam_policy_document" "escritura_apis" {
  for_each = local.ramas_por_entorno

  statement {
    sid       = "CrearApisConSuEtiqueta"
    actions   = ["apigateway:POST"]
    resources = ["${local.arn_apigateway}/restapis"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  # Los recursos, métodos, despliegues y stages de una API heredan sus etiquetas, así que la etiqueta
  # de la API limita todo lo que cuelga de ella.
  statement {
    sid       = "CambiarLasApisDelEntorno"
    actions   = ["apigateway:DELETE", "apigateway:PATCH", "apigateway:POST", "apigateway:PUT"]
    resources = ["${local.arn_apigateway}/restapis/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid       = "EtiquetarLasApisDelEntorno"
    actions   = ["apigateway:DELETE", "apigateway:PUT"]
    resources = ["${local.arn_apigateway}/tags/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid       = "PasarRolesAApiGateway"
    actions   = ["iam:PassRole"]
    resources = ["${local.arn_iam}:role/${local.proyecto}-${each.key}-*"]

    condition {
      test     = "StringEquals"
      variable = "iam:PassedToService"
      values   = ["apigateway.amazonaws.com"]
    }
  }

  statement {
    sid = "WafRegionalDelEntorno"
    actions = [
      "wafv2:AssociateWebACL",
      "wafv2:CreateWebACL",
      "wafv2:DeleteWebACL",
      "wafv2:DisassociateWebACL",
      "wafv2:TagResource",
      "wafv2:UntagResource",
      "wafv2:UpdateWebACL",
    ]
    resources = ["${local.arn_waf_regional}/webacl/${local.proyecto}-${each.key}-*/*"]
  }

  # Crear o cambiar el WAF también se autoriza sobre las reglas administradas de AWS que usa.
  statement {
    sid       = "ReglasAdministradasDelWafRegional"
    actions   = ["wafv2:CreateWebACL", "wafv2:UpdateWebACL"]
    resources = ["${local.arn_waf_regional}/managedruleset/*/*"]
  }

  # Asociar el WAF a un stage pide permiso de WAF sobre el WAF, que va por su nombre, y de API Gateway
  # sobre el stage. API Gateway no revisa la etiqueta del stage en esta acción aunque la tenga, así que
  # no se puede acotar por entorno; lo que limita es que cada entorno solo asocia su propio WAF.
  statement {
    sid       = "PonerElWafEnLosStages"
    actions   = ["apigateway:SetWebACL"]
    resources = ["${local.arn_apigateway}/restapis/*/stages/*"]
  }

  # Soltar el WAF de un stage solo pide permiso sobre el stage, sin nombrar el WAF, y por eso tampoco
  # se puede acotar. Solo lo tienen dev y qa, que se destruyen; prod no, para que nadie le quite el
  # WAF a la API de otro entorno desde ellos.
  dynamic "statement" {
    for_each = each.key == "prod" ? [] : [true]

    content {
      sid       = "SoltarElWafAlDestruirElEntorno"
      actions   = ["wafv2:DisassociateWebACL"]
      resources = ["${local.arn_apigateway}/restapis/*/stages/*"]
    }
  }
}

resource "aws_iam_policy" "escritura_apis" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-apis-${each.key}"
  description = "Crea, cambia y borra las APIs de API Gateway del entorno ${each.key} y su WAF regional, solo con su etiqueta o su nombre."
  policy      = data.aws_iam_policy_document.escritura_apis[each.key].json

  tags = {
    Name = "${local.proyecto}-github-apis-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_apis" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_apis[each.key].arn
}
