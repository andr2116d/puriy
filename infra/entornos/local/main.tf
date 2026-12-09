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

module "medios" {
  source = "../../modulos/medios"

  proyecto                  = local.proyecto
  entorno                   = local.entorno
  web_acl_arn               = module.proteccion.web_acl_arn
  funcion_redimensionar_arn = module.redimensionar_foto.lambda_function_arn
  origenes_permitidos       = ["http://localhost:5173"]
}

module "redimensionar_foto" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "redimensionar-foto"
  descripcion            = "Crea los tamaños de cada foto nueva de un bus."
  memoria_mb             = 1024
  tiempo_limite_segundos = 60
  retencion_logs_dias    = 30
  codigo = {
    bucket = aws_s3_object.redimensionar_foto.bucket
    clave  = aws_s3_object.redimensionar_foto.key
  }
  # La política se conoce recién al aplicar, porque nombra el bucket y la llave nuevos; format la
  # marca como texto desde el plan, así el módulo sabe que debe crearla.
  permisos_json = format("%s", module.medios.permisos_redimensionar_json)

  variables_entorno = {
    BUCKET_MEDIOS = module.medios.bucket_id
    # LocalStack solo reconoce el bucket en el nombre del servidor si empieza con s3.
    AWS_ENDPOINT_URL_S3 = "http://s3.localhost.localstack.cloud:4566"
  }
}

# El trabajador del núcleo publica aquí SalidaModificada. Las colas llegan con quienes avisan a los
# pasajeros; mientras tanto el tema ya existe, así el evento no queda trabado detrás de los demás.
module "salidas" {
  source = "../../modulos/mensajeria"

  proyecto = local.proyecto
  entorno  = local.entorno
  tema     = "salidas"
}
