locals {
  nombre_confirmacion = "${var.proyecto}-${var.entorno}-confirmar-cuenta"
}

# El disparador solo sale por HTTPS a KMS, para leer el documento cifrado, y a PostgreSQL en el proxy.
# Nadie entra a él.
resource "aws_security_group" "confirmacion" {
  #checkov:skip=CKV2_AWS_5:el entorno lo pone en la red del disparador, que la revisión del módulo no ve
  count = var.red == null ? 0 : 1

  name        = local.nombre_confirmacion
  description = "Salida del disparador que confirma las cuentas: HTTPS y PostgreSQL en el RDS Proxy."
  vpc_id      = var.red.vpc_id

  tags = {
    Name = local.nombre_confirmacion
  }
}

#trivy:ignore:AWS-0104 la salida es solo HTTPS, por el NAT, y el filtro de DNS de la red solo resuelve AWS y la pasarela
resource "aws_vpc_security_group_egress_rule" "confirmacion_https" {
  count = var.red == null ? 0 : 1

  security_group_id = aws_security_group.confirmacion[0].id
  description       = "HTTPS a KMS por el NAT."
  ip_protocol       = "tcp"
  from_port         = 443
  to_port           = 443
  cidr_ipv4         = "0.0.0.0/0"

  tags = {
    Name = "${local.nombre_confirmacion}-https"
  }
}

resource "aws_vpc_security_group_egress_rule" "confirmacion_proxy" {
  count = var.red == null ? 0 : 1

  security_group_id            = aws_security_group.confirmacion[0].id
  description                  = "PostgreSQL en el RDS Proxy."
  ip_protocol                  = "tcp"
  from_port                    = 5432
  to_port                      = 5432
  referenced_security_group_id = var.proxy_grupo_seguridad_id

  tags = {
    Name = "${local.nombre_confirmacion}-proxy"
  }
}
