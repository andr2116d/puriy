locals {
  # El dominio está en GoDaddy; solo este subdominio se delega a Route 53, así lo que ya vive en la
  # raíz del dominio no cambia.
  zona = "puriy.andr2116d.online"

  # Route 53 solo registra las consultas en un grupo de logs de us-east-1.
  region_consultas_dns = "us-east-1"
  logs_consultas_dns   = "/aws/route53/${local.zona}"
  arn_consultas_dns    = "arn:aws:logs:${local.region_consultas_dns}:${var.cuenta_id}:log-group:${local.logs_consultas_dns}"
}

resource "aws_route53_zone" "this" {
  #checkov:skip=CKV2_AWS_38:DNSSEC necesita publicar el registro DS en la zona padre, que está en GoDaddy fuera de Terraform; se activa si el dominio pasa a Route 53
  name          = local.zona
  comment       = "Zona de Puriy; los entornos crean aquí sus registros."
  force_destroy = false

  tags = {
    Name = local.zona
  }

  lifecycle {
    prevent_destroy = true
  }
}

data "aws_iam_policy_document" "llave_consultas_dns" {
  #checkov:skip=CKV_AWS_109:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_111:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_356:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso

  statement {
    sid       = "CuentaAdministraLaLlave"
    actions   = ["kms:*"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${var.cuenta_id}:root"]
    }
  }

  statement {
    sid       = "LogsCifraLasConsultas"
    actions   = ["kms:Encrypt", "kms:Decrypt", "kms:ReEncrypt*", "kms:GenerateDataKey*", "kms:Describe*"]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["logs.${local.region_consultas_dns}.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "kms:EncryptionContext:aws:logs:arn"
      values   = [local.arn_consultas_dns]
    }
  }
}

resource "aws_kms_key" "consultas_dns" {
  region = local.region_consultas_dns

  description             = "Cifra las consultas DNS de la zona de Puriy."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave_consultas_dns.json

  tags = {
    Name = "${local.proyecto}-consultas-dns"
  }
}

resource "aws_kms_alias" "consultas_dns" {
  region = local.region_consultas_dns

  name          = "alias/${local.proyecto}-consultas-dns"
  target_key_id = aws_kms_key.consultas_dns.key_id
}

resource "aws_cloudwatch_log_group" "consultas_dns" {
  region = local.region_consultas_dns

  name              = local.logs_consultas_dns
  retention_in_days = 365
  kms_key_id        = aws_kms_key.consultas_dns.arn

  tags = {
    Name = local.logs_consultas_dns
  }
}

data "aws_iam_policy_document" "escritura_consultas_dns" {
  statement {
    sid       = "Route53EscribeLasConsultas"
    actions   = ["logs:CreateLogStream", "logs:PutLogEvents"]
    resources = ["${local.arn_consultas_dns}:*"]

    principals {
      type        = "Service"
      identifiers = ["route53.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [var.cuenta_id]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = [aws_route53_zone.this.arn]
    }
  }
}

resource "aws_cloudwatch_log_resource_policy" "consultas_dns" {
  region = local.region_consultas_dns

  policy_name     = "${local.proyecto}-consultas-dns"
  policy_document = data.aws_iam_policy_document.escritura_consultas_dns.json
}

resource "aws_route53_query_log" "this" {
  zone_id                  = aws_route53_zone.this.zone_id
  cloudwatch_log_group_arn = aws_cloudwatch_log_group.consultas_dns.arn

  depends_on = [aws_cloudwatch_log_resource_policy.consultas_dns]
}
