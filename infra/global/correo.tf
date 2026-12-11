locals {
  arn_ses = "arn:aws:ses:${var.region}:${var.cuenta_id}:identity"
}

# La identidad de SES se llama como el dominio de cada entorno, así que cada despliegue se limita a la
# suya por el nombre.
data "aws_iam_policy_document" "lectura_correo" {
  statement {
    sid       = "LeerLasIdentidadesDeCorreo"
    actions   = ["ses:GetEmailIdentity", "ses:ListTagsForResource"]
    resources = [for dominio in values(local.dominios) : "${local.arn_ses}/${dominio}"]
  }
}

data "aws_iam_policy_document" "escritura_correo" {
  for_each = local.ramas_por_entorno

  statement {
    sid = "IdentidadDeCorreoDelEntorno"
    actions = [
      "ses:CreateEmailIdentity",
      "ses:DeleteEmailIdentity",
      "ses:PutEmailIdentityDkimSigningAttributes",
      "ses:PutEmailIdentityMailFromAttributes",
      "ses:TagResource",
      "ses:UntagResource",
    ]
    resources = ["${local.arn_ses}/${local.dominios[each.key]}"]
  }

  # Cognito manda sus correos por SES con un rol propio, que se crea la primera vez que un grupo de
  # usuarios usa una identidad de SES.
  statement {
    sid       = "CrearElRolDeCorreoDeCognito"
    actions   = ["iam:CreateServiceLinkedRole"]
    resources = ["arn:aws:iam::${var.cuenta_id}:role/aws-service-role/email.cognito-idp.amazonaws.com/AWSServiceRoleForAmazonCognitoIdpEmailService"]

    condition {
      test     = "StringEquals"
      variable = "iam:AWSServiceName"
      values   = ["email.cognito-idp.amazonaws.com"]
    }
  }
}

resource "aws_iam_policy" "escritura_correo" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-correo-${each.key}"
  description = "Crea, cambia y borra la identidad de SES del dominio del entorno ${each.key}."
  policy      = data.aws_iam_policy_document.escritura_correo[each.key].json

  tags = {
    Name = "${local.proyecto}-github-correo-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_correo" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_correo[each.key].arn
}
