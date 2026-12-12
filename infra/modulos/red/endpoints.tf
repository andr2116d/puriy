data "aws_iam_policy_document" "endpoint_s3" {
  # El endpoint no da permisos, solo limita lo que pasa por él: aunque un rol pueda leer cualquier bucket,
  # desde la red solo se llega a los de esta cuenta.
  statement {
    sid       = "SoloBucketsDeLaCuenta"
    actions   = ["s3:GetObject", "s3:PutObject", "s3:ListBucket"]
    resources = ["*"]

    principals {
      type        = "*"
      identifiers = ["*"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }
  }

  # Las capas de las imágenes de ECR viven en un bucket de AWS, fuera de la cuenta.
  statement {
    sid       = "CapasDeImagenesDeEcr"
    actions   = ["s3:GetObject"]
    resources = ["arn:aws:s3:::prod-${data.aws_region.this.region}-starport-layer-bucket/*"]

    principals {
      type        = "*"
      identifiers = ["*"]
    }
  }
}

resource "aws_vpc_endpoint" "s3" {
  vpc_id            = aws_vpc.this.id
  service_name      = "com.amazonaws.${data.aws_region.this.region}.s3"
  vpc_endpoint_type = "Gateway"
  route_table_ids   = [for tabla in aws_route_table.privada : tabla.id]
  policy            = data.aws_iam_policy_document.endpoint_s3.json

  tags = {
    Name = "${local.nombre}-s3"
  }
}

resource "aws_security_group" "endpoints" {
  count = length(var.servicios_privados) > 0 ? 1 : 0

  name        = "${local.nombre}-endpoints"
  description = "Endpoints privados de servicios de AWS: solo HTTPS desde las subredes privadas."
  vpc_id      = aws_vpc.this.id

  tags = {
    Name = "${local.nombre}-endpoints"
  }
}

resource "aws_vpc_security_group_ingress_rule" "endpoints" {
  for_each = length(var.servicios_privados) > 0 ? aws_subnet.privada : {}

  security_group_id = aws_security_group.endpoints[0].id
  description       = "HTTPS desde la subred privada de ${each.key}."
  ip_protocol       = "tcp"
  from_port         = 443
  to_port           = 443
  cidr_ipv4         = each.value.cidr_block

  tags = {
    Name = "${local.nombre}-endpoints-${each.key}"
  }
}

resource "aws_vpc_endpoint" "interfaz" {
  for_each = var.servicios_privados

  vpc_id              = aws_vpc.this.id
  service_name        = "com.amazonaws.${data.aws_region.this.region}.${each.key}"
  vpc_endpoint_type   = "Interface"
  private_dns_enabled = true
  subnet_ids          = var.endpoints_por_zona ? [for subred in aws_subnet.privada : subred.id] : [aws_subnet.privada[var.zonas[0]].id]
  security_group_ids  = [aws_security_group.endpoints[0].id]

  tags = {
    Name = "${local.nombre}-${each.key}"
  }
}
