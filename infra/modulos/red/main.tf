locals {
  nombre = "${var.proyecto}-${var.entorno}"
  zonas  = { for indice, zona in var.zonas : zona => indice }

  # Sin NAT por zona, todas las subredes privadas salen por el NAT de la primera zona.
  zonas_con_nat = !var.nat_habilitado ? {} : var.nat_por_zona ? local.zonas : { (var.zonas[0]) = 0 }
  nat_de_zona   = var.nat_habilitado ? { for zona in var.zonas : zona => var.nat_por_zona ? zona : var.zonas[0] } : {}
}

data "aws_caller_identity" "this" {}

data "aws_region" "this" {}

resource "aws_vpc" "this" {
  cidr_block           = var.cidr
  enable_dns_support   = true
  enable_dns_hostnames = true

  tags = {
    Name = local.nombre
  }
}

resource "aws_internet_gateway" "this" {
  vpc_id = aws_vpc.this.id

  tags = {
    Name = local.nombre
  }
}

# Cada capa toma un bloque de /20 por zona: las públicas desde el 0, las privadas desde el 4 y las de
# datos desde el 8, así una tercera zona entra sin mover nada.
resource "aws_subnet" "publica" {
  for_each = local.zonas

  vpc_id                  = aws_vpc.this.id
  availability_zone       = each.key
  cidr_block              = cidrsubnet(var.cidr, 4, each.value)
  map_public_ip_on_launch = false

  tags = {
    Name = "${local.nombre}-publica-${each.key}"
    Capa = "publica"
  }
}

resource "aws_subnet" "privada" {
  for_each = local.zonas

  vpc_id                  = aws_vpc.this.id
  availability_zone       = each.key
  cidr_block              = cidrsubnet(var.cidr, 4, 4 + each.value)
  map_public_ip_on_launch = false

  tags = {
    Name = "${local.nombre}-privada-${each.key}"
    Capa = "privada"
  }
}

resource "aws_subnet" "datos" {
  for_each = local.zonas

  vpc_id                  = aws_vpc.this.id
  availability_zone       = each.key
  cidr_block              = cidrsubnet(var.cidr, 4, 8 + each.value)
  map_public_ip_on_launch = false

  tags = {
    Name = "${local.nombre}-datos-${each.key}"
    Capa = "datos"
  }
}

resource "aws_route_table" "publica" {
  vpc_id = aws_vpc.this.id

  tags = {
    Name = "${local.nombre}-publica"
  }
}

resource "aws_route" "publica_salida" {
  route_table_id         = aws_route_table.publica.id
  destination_cidr_block = "0.0.0.0/0"
  gateway_id             = aws_internet_gateway.this.id
}

resource "aws_route_table_association" "publica" {
  for_each = aws_subnet.publica

  subnet_id      = each.value.id
  route_table_id = aws_route_table.publica.id
}

resource "aws_eip" "nat" {
  for_each = local.zonas_con_nat

  domain = "vpc"

  tags = {
    Name = "${local.nombre}-nat-${each.key}"
  }
}

resource "aws_nat_gateway" "this" {
  for_each = local.zonas_con_nat

  allocation_id = aws_eip.nat[each.key].id
  subnet_id     = aws_subnet.publica[each.key].id

  tags = {
    Name = "${local.nombre}-${each.key}"
  }

  depends_on = [aws_internet_gateway.this]
}

resource "aws_route_table" "privada" {
  for_each = local.zonas

  vpc_id = aws_vpc.this.id

  tags = {
    Name = "${local.nombre}-privada-${each.key}"
  }
}

resource "aws_route" "privada_salida" {
  for_each = local.nat_de_zona

  route_table_id         = aws_route_table.privada[each.key].id
  destination_cidr_block = "0.0.0.0/0"
  nat_gateway_id         = aws_nat_gateway.this[each.value].id
}

resource "aws_route_table_association" "privada" {
  for_each = aws_subnet.privada

  subnet_id      = each.value.id
  route_table_id = aws_route_table.privada[each.key].id
}

# La capa de datos no tiene ninguna ruta propia: solo alcanza lo que está dentro de la VPC.
resource "aws_route_table" "datos" {
  vpc_id = aws_vpc.this.id

  tags = {
    Name = "${local.nombre}-datos"
  }
}

resource "aws_route_table_association" "datos" {
  for_each = aws_subnet.datos

  subnet_id      = each.value.id
  route_table_id = aws_route_table.datos.id
}
