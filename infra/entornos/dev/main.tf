locals {
  proyecto = "puriy-project"
  entorno  = "dev"
}

module "red" {
  source = "../../modulos/red"

  proyecto          = local.proyecto
  entorno           = local.entorno
  cidr              = "10.10.0.0/16"
  zonas             = ["${var.region}a", "${var.region}b"]
  nat_habilitado    = false
  dominios_externos = ["api.culqi.com"]
}

module "base_datos" {
  source = "../../modulos/base-datos"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  vpc_id                        = module.red.vpc_id
  subred_ids                    = module.red.subred_datos_ids
  clase_instancia               = "db.t4g.micro"
  almacenamiento_gb             = 20
  retencion_respaldos_dias      = 7
  multi_az                      = false
  proteccion_borrado_habilitada = false
}

module "identidad" {
  source = "../../modulos/identidad"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  duracion_sesion_horas         = 12
  proteccion_borrado_habilitada = false
}

module "proteccion" {
  source = "../../modulos/proteccion"

  proyecto            = local.proyecto
  entorno             = local.entorno
  retencion_logs_dias = 30
}
