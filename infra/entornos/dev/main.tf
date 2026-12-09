locals {
  proyecto = "puriy-project"
  entorno  = "dev"
  dominio  = "dev.puriy.andr2116d.online"
}

# La zona y el repositorio de la imagen viven en global y los comparten los tres entornos.
data "aws_route53_zone" "puriy" {
  name = "puriy.andr2116d.online"
}

data "aws_ecr_repository" "api" {
  name = "${local.proyecto}-api"
}

module "red" {
  source = "../../modulos/red"

  proyecto           = local.proyecto
  entorno            = local.entorno
  cidr               = "10.10.0.0/16"
  zonas              = ["${var.region}a", "${var.region}b"]
  nat_habilitado     = true
  dominios_externos  = ["api.culqi.com"]
  servicios_privados = ["ecr.api", "ecr.dkr", "logs"]
  endpoints_por_zona = false
}

module "base_datos" {
  source = "../../modulos/base-datos"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  vpc_id                        = module.red.vpc_id
  subred_ids                    = module.red.subred_datos_ids
  grupos_permitidos_ids         = { api = module.api.grupo_seguridad_tareas_id }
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

module "api" {
  source = "../../modulos/api"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  vpc_id                        = module.red.vpc_id
  vpc_cidr_block                = module.red.vpc_cidr_block
  subred_ids                    = module.red.subred_privada_ids
  dominio                       = "api.${local.dominio}"
  zona_id                       = data.aws_route53_zone.puriy.zone_id
  imagen                        = "${data.aws_ecr_repository.api.repository_url}:${var.imagen_api_etiqueta}"
  repositorio_imagen_arn        = data.aws_ecr_repository.api.arn
  cpu                           = 256
  memoria_mb                    = 512
  tareas                        = 1
  spot_habilitado               = true
  retencion_logs_dias           = 30
  proteccion_borrado_habilitada = false
  salida_internet_habilitada    = true
  grupos_permitidos_ids         = { cloudfront = module.frontend.grupo_seguridad_cloudfront_id }

  base_datos = {
    host                      = module.base_datos.db_instance_address
    puerto                    = module.base_datos.db_instance_port
    nombre                    = module.base_datos.db_name
    resource_id               = module.base_datos.db_instance_resource_id
    grupo_seguridad_id        = module.base_datos.grupo_seguridad_id
    secreto_administrador_arn = module.base_datos.secreto_administrador_arn
    llave_arn                 = module.base_datos.llave_arn
  }

  variables_entorno = {
    COGNITO_EMISOR_PASAJEROS  = module.identidad.emisores["pasajeros"]
    COGNITO_EMISOR_PERSONAL   = module.identidad.emisores["personal"]
    COGNITO_CLIENTE_PASAJEROS = module.identidad.cliente_ids["pasajeros"]
    COGNITO_CLIENTE_PERSONAL  = module.identidad.cliente_ids["personal"]
  }
}

module "frontend" {
  source = "../../modulos/frontend"

  proyecto        = local.proyecto
  entorno         = local.entorno
  dominio         = local.dominio
  zona_id         = data.aws_route53_zone.puriy.zone_id
  web_acl_arn     = module.proteccion.web_acl_arn
  vpc_id          = module.red.vpc_id
  balanceador_arn = module.api.balanceador_arn
  dominio_api     = module.api.certificado_domain_name

  configuracion = {
    cognito = {
      region            = var.region
      cliente_pasajeros = module.identidad.cliente_ids["pasajeros"]
      cliente_personal  = module.identidad.cliente_ids["personal"]
    }
  }
}

# La regla de PostgreSQL se identificaba por el ID del grupo de las tareas; ahora por su nombre.
moved {
  from = module.base_datos.aws_vpc_security_group_ingress_rule.postgres["sg-0ecb071d70884305d"]
  to   = module.base_datos.aws_vpc_security_group_ingress_rule.postgres["api"]
}
