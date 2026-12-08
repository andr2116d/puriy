# tflint-ignore-file: aws_cognito_user_pool_client_invalid_name # LocalStack fija el ID del cliente con un nombre que lleva ":", que AWS no acepta

locals {
  proyecto = "puriy-project"
  entorno  = "local"
}

module "red" {
  source = "../../modulos/red"

  proyecto          = local.proyecto
  entorno           = local.entorno
  cidr              = "10.0.0.0/16"
  zonas             = ["${var.region}a", "${var.region}b"]
  nat_habilitado    = false
  dominios_externos = ["api.culqi.com"]
}

module "identidad" {
  source = "../../modulos/identidad"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  duracion_sesion_horas         = 12
  proteccion_borrado_habilitada = false

  # Los mismos IDs que usan la API y la web en compose.yaml.
  ids_fijos = {
    pasajeros = { user_pool = "${var.region}_PasajerosLocal", cliente = "pasajeroslocal" }
    personal  = { user_pool = "${var.region}_PersonalLocal", cliente = "personallocal" }
  }
}

module "proteccion" {
  source = "../../modulos/proteccion"

  proyecto            = local.proyecto
  entorno             = local.entorno
  retencion_logs_dias = 30
}
