locals {
  # Los servicios de AWS se resuelven siempre, porque sin ellos nada funciona; los nombres internos de
  # la VPC terminan en .internal.
  dominios_aws = ["amazonaws.com", "*.amazonaws.com", "*.api.aws", "*.internal"]

  # AWS guarda cada dominio con punto final; escritos igual, Terraform no los vuelve a cambiar en cada
  # despliegue.
  dominios_permitidos = [for dominio in concat(local.dominios_aws, var.dominios_externos) : trimsuffix(dominio, ".") == dominio ? "${dominio}." : dominio]
}

# El filtro de DNS hace que, aunque algo dentro de la red quede comprometido, no pueda mandar datos a
# un dominio cualquiera: solo se resuelven AWS y los dominios externos que se piden.
resource "aws_route53_resolver_firewall_domain_list" "permitidos" {
  name    = "${local.nombre}-permitidos"
  domains = local.dominios_permitidos

  tags = {
    Name = "${local.nombre}-permitidos"
  }
}

resource "aws_route53_resolver_firewall_domain_list" "todos" {
  name    = "${local.nombre}-todos"
  domains = ["*."]

  tags = {
    Name = "${local.nombre}-todos"
  }
}

resource "aws_route53_resolver_firewall_rule_group" "this" {
  name = local.nombre

  tags = {
    Name = local.nombre
  }
}

resource "aws_route53_resolver_firewall_rule" "permitir" {
  name                    = "permitir-conocidos"
  action                  = "ALLOW"
  firewall_domain_list_id = aws_route53_resolver_firewall_domain_list.permitidos.id
  firewall_rule_group_id  = aws_route53_resolver_firewall_rule_group.this.id
  priority                = 100
}

resource "aws_route53_resolver_firewall_rule" "bloquear" {
  name                    = "bloquear-el-resto"
  action                  = "BLOCK"
  block_response          = "NXDOMAIN"
  firewall_domain_list_id = aws_route53_resolver_firewall_domain_list.todos.id
  firewall_rule_group_id  = aws_route53_resolver_firewall_rule_group.this.id
  priority                = 200
}

resource "aws_route53_resolver_firewall_rule_group_association" "this" {
  name                   = local.nombre
  firewall_rule_group_id = aws_route53_resolver_firewall_rule_group.this.id
  vpc_id                 = aws_vpc.this.id
  priority               = 101

  tags = {
    Name = local.nombre
  }
}

resource "aws_route53_resolver_firewall_config" "this" {
  resource_id        = aws_vpc.this.id
  firewall_fail_open = "DISABLED"
}
