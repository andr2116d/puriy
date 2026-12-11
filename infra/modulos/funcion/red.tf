# Nadie entra a la Lambda: solo sale por HTTPS a los servicios de AWS y a PostgreSQL en el proxy.
resource "aws_security_group" "this" {
  #checkov:skip=CKV2_AWS_5:va en la red de la Lambda de este módulo, que la revisión no sigue
  count = var.red == null ? 0 : 1

  name        = local.nombre
  description = "Salida de la Lambda ${var.nombre}: HTTPS a AWS y PostgreSQL en el RDS Proxy."
  vpc_id      = var.red.vpc_id

  tags = {
    Name = local.nombre
  }

  # El nombre y la descripción solo cuentan al crearlo, y cambiarlos reemplaza un grupo que la Lambda
  # está usando. Los grupos que existían antes de este módulo pasan a él tal como eran.
  lifecycle {
    ignore_changes = [name, description]
  }
}

#trivy:ignore:AWS-0104 la salida es solo HTTPS, por el NAT, y el filtro de DNS de la red solo resuelve AWS y los dominios permitidos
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
  referenced_security_group_id = var.proxy_grupo_seguridad_id

  tags = {
    Name = "${local.nombre}-proxy"
  }
}
