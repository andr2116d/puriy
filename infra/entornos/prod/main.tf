locals {
  proyecto = "puriy-project"
  entorno  = "prod"
}

module "red" {
  source = "../../modulos/red"

  proyecto          = local.proyecto
  entorno           = local.entorno
  cidr              = "10.30.0.0/16"
  zonas             = ["${var.region}a", "${var.region}b"]
  nat_habilitado    = false
  nat_por_zona      = true
  dominios_externos = ["api.culqi.com"]
}
