locals {
  nombre    = "${var.proyecto}-${var.entorno}-correo"
  remitente = "no-reply@${var.dominio}"
  # Con un MAIL FROM propio, el SPF queda alineado con el remitente y DMARC lo acepta aunque falle DKIM.
  mail_from      = "correo.${var.dominio}"
  publica_en_dns = var.zona_id != null
}

data "aws_region" "this" {}

resource "aws_sesv2_email_identity" "this" {
  email_identity = var.dominio

  dkim_signing_attributes {
    next_signing_key_length = "RSA_2048_BIT"
  }

  tags = {
    Name = local.nombre
  }
}

# SES confirma el dominio y firma con DKIM cuando encuentra estos tres registros.
resource "aws_route53_record" "dkim" {
  count = local.publica_en_dns ? 3 : 0

  zone_id = var.zona_id
  name    = "${aws_sesv2_email_identity.this.dkim_signing_attributes[0].tokens[count.index]}._domainkey.${var.dominio}"
  type    = "CNAME"
  ttl     = 1800
  records = ["${aws_sesv2_email_identity.this.dkim_signing_attributes[0].tokens[count.index]}.dkim.amazonses.com"]
}

resource "aws_sesv2_email_identity_mail_from_attributes" "this" {
  count = local.publica_en_dns ? 1 : 0

  email_identity         = aws_sesv2_email_identity.this.email_identity
  mail_from_domain       = local.mail_from
  behavior_on_mx_failure = "USE_DEFAULT_VALUE"
}

resource "aws_route53_record" "mail_from_mx" {
  count = local.publica_en_dns ? 1 : 0

  zone_id = var.zona_id
  name    = local.mail_from
  type    = "MX"
  ttl     = 1800
  records = ["10 feedback-smtp.${data.aws_region.this.region}.amazonses.com"]
}

resource "aws_route53_record" "mail_from_spf" {
  count = local.publica_en_dns ? 1 : 0

  zone_id = var.zona_id
  name    = local.mail_from
  type    = "TXT"
  ttl     = 1800
  records = ["v=spf1 include:amazonses.com ~all"]
}

# Los correos que dicen venir del dominio sin la firma de SES van a cuarentena, así nadie se hace pasar
# por Puriy para pedir un código.
resource "aws_route53_record" "dmarc" {
  count = local.publica_en_dns ? 1 : 0

  zone_id = var.zona_id
  name    = "_dmarc.${var.dominio}"
  type    = "TXT"
  ttl     = 1800
  records = ["v=DMARC1; p=quarantine; adkim=r; aspf=r"]
}

data "aws_iam_policy_document" "enviar" {
  statement {
    sid       = "MandarComoNoReply"
    actions   = ["ses:SendEmail"]
    resources = [aws_sesv2_email_identity.this.arn, aws_sesv2_configuration_set.this.arn]

    condition {
      test     = "StringEquals"
      variable = "ses:FromAddress"
      values   = [local.remitente]
    }
  }
}

resource "aws_iam_role_policy" "enviar" {
  count = var.rol_api_name == null ? 0 : 1

  name   = "mandar-correos"
  role   = var.rol_api_name
  policy = data.aws_iam_policy_document.enviar.json
}
