locals {
  # Las reglas de muestreo son de toda la cuenta y dos no pueden compartir prioridad: cada entorno
  # tiene la suya, todas por debajo de la regla por defecto de X-Ray (10000).
  prioridad_muestreo = {
    local = 1000
    dev   = 1010
    qa    = 1020
    prod  = 1030
  }
}

resource "aws_xray_group" "errores" {
  group_name        = "${local.nombre}-errores"
  filter_expression = "fault = true OR error = true"

  insights_configuration {
    insights_enabled      = true
    notifications_enabled = true
  }

  tags = {
    Name = "${local.nombre}-errores"
  }
}

# Mismo umbral que la alarma de latencia: 2 segundos.
resource "aws_xray_group" "lentas" {
  group_name        = "${local.nombre}-lentas"
  filter_expression = "responsetime >= 2"

  insights_configuration {
    insights_enabled      = true
    notifications_enabled = true
  }

  tags = {
    Name = "${local.nombre}-lentas"
  }
}

# Solo vale para los servicios que se llaman como el entorno (puriy-project-dev-*), para no tocar
# las trazas de otro entorno de la misma cuenta.
resource "aws_xray_sampling_rule" "this" {
  rule_name      = "${local.nombre}-muestreo"
  priority       = local.prioridad_muestreo[var.entorno]
  version        = 1
  reservoir_size = 1
  fixed_rate     = 0.05
  service_name   = "${local.nombre}-*"
  service_type   = "*"
  host           = "*"
  http_method    = "*"
  url_path       = "*"
  resource_arn   = "*"

  tags = {
    Name = "${local.nombre}-muestreo"
  }
}