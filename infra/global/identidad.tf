locals {
  arn_cognito = "arn:aws:cognito-idp:${var.region}:${var.cuenta_id}:userpool/*"
}

# El ARN de un grupo de usuarios lleva un ID que AWS inventa al crearlo, no su nombre; por eso el
# entorno se reconoce por su etiqueta y no por el prefijo.
data "aws_iam_policy_document" "lectura_identidad" {
  statement {
    sid = "LeerLasCuentas"
    actions = [
      "cognito-idp:DescribeUserPool",
      "cognito-idp:DescribeUserPoolClient",
      "cognito-idp:GetGroup",
      "cognito-idp:GetUserPoolMfaConfig",
      "cognito-idp:ListTagsForResource",
    ]
    resources = [local.arn_cognito]
  }
}

data "aws_iam_policy_document" "escritura_identidad" {
  for_each = local.ramas_por_entorno

  # Crear un grupo de usuarios no se puede limitar por recurso, porque todavía no existe; se limita
  # a que nazca con la etiqueta del entorno.
  #checkov:skip=CKV_AWS_356:CreateUserPool no acepta un recurso, se limita por la etiqueta del entorno
  statement {
    sid       = "CrearCuentasConSuEtiqueta"
    actions   = ["cognito-idp:CreateUserPool"]
    resources = ["*"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid = "CuentasDelEntorno"
    actions = [
      "cognito-idp:CreateGroup",
      "cognito-idp:CreateUserPoolClient",
      "cognito-idp:DeleteGroup",
      "cognito-idp:DeleteUserPool",
      "cognito-idp:DeleteUserPoolClient",
      "cognito-idp:SetUserPoolMfaConfig",
      "cognito-idp:TagResource",
      "cognito-idp:UntagResource",
      "cognito-idp:UpdateGroup",
      "cognito-idp:UpdateUserPool",
      "cognito-idp:UpdateUserPoolClient",
    ]
    resources = [local.arn_cognito]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }
}

resource "aws_iam_policy" "lectura_identidad" {
  name        = "${local.proyecto}-github-leer-identidad"
  description = "Lectura de las cuentas de Cognito de todos los entornos, para el plan y para refrescar antes de desplegar."
  policy      = data.aws_iam_policy_document.lectura_identidad.json

  tags = {
    Name = "${local.proyecto}-github-leer-identidad"
  }
}

resource "aws_iam_policy" "escritura_identidad" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-identidad-${each.key}"
  description = "Crea, cambia y borra las cuentas de Cognito del entorno ${each.key}, solo con su etiqueta."
  policy      = data.aws_iam_policy_document.escritura_identidad[each.key].json

  tags = {
    Name = "${local.proyecto}-github-identidad-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "plan_lectura_identidad" {
  role       = aws_iam_role.plan.name
  policy_arn = aws_iam_policy.lectura_identidad.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_lectura_identidad" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.lectura_identidad.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_identidad" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_identidad[each.key].arn
}
