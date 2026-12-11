# Nadie entra a la Lambda: solo sale por HTTPS a SQS, KMS, S3 y Secrets Manager, y a PostgreSQL en
# el proxy.
resource "aws_security_group" "this" {
  #checkov:skip=CKV2_AWS_5:el entorno lo pone en la red de la Lambda, que la revisión del módulo no ve
  count = var.red == null ? 0 : 1

  name        = local.nombre
  description = "Salida de la Lambda emitir-comprobante: HTTPS a AWS y PostgreSQL en el RDS Proxy."
  vpc_id      = var.red.vpc_id

  tags = {
    Name = local.nombre
  }
}

#trivy:ignore:AWS-0104 la salida es solo HTTPS, por el NAT, y el filtro de DNS de la red solo resuelve AWS
resource "aws_vpc_security_group_egress_rule" "https" {
  count = var.red == null ? 0 : 1

  security_group_id = aws_security_group.this[0].id
  description       = "HTTPS a los servicios de AWS por el NAT."
  ip_protocol       = "tcp"
  from_port         = 443
  to_port           = 443
  cidr_ipv4         = "0.0.0.0/0"

  tags = {
    Name = "${local.nombre}-https"
  }
}

resource "aws_vpc_security_group_egress_rule" "proxy" {
  count = var.red == null ? 0 : 1

  security_group_id            = aws_security_group.this[0].id
  description                  = "PostgreSQL en el RDS Proxy."
  ip_protocol                  = "tcp"
  from_port                    = 5432
  to_port                      = 5432
  referenced_security_group_id = var.base_datos.grupo_seguridad_id

  tags = {
    Name = "${local.nombre}-proxy"
  }
}
