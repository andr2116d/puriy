locals {
  # El dominio está en GoDaddy; solo este subdominio se delega a Route 53, así lo que ya vive en la
  # raíz del dominio no cambia.
  zona = "puriy.andr2116d.online"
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
