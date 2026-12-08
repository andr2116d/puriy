locals {
  proyecto = "puriy-project"
  entorno  = "qa"
}

module "red" {
  source = "../../modulos/red"

  proyecto          = local.proyecto
  entorno           = local.entorno
  cidr              = "10.20.0.0/16"
  zonas             = ["${var.region}a", "${var.region}b"]
  dominios_externos = ["api.culqi.com"]
}
