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

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  proteccion_borrado_habilitada = false
  web_acl_arn                   = module.proteccion.web_acl_arn
  funcion_redimensionar_arn     = module.redimensionar_foto.lambda_function_arn
  origenes_permitidos           = ["http://localhost:5173"]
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

# El trabajador publica aquí cada asiento que se aparta o se libera, y la Lambda lo lleva al canal
# de su salida.
module "asientos" {
  source = "../../modulos/mensajeria"

  proyecto = local.proyecto
  entorno  = local.entorno
  tema     = "asientos"
  colas    = { publicar-asientos = {} }
}

module "tiempo_real" {
  source = "../../modulos/tiempo-real"

  proyecto                  = local.proyecto
  entorno                   = local.entorno
  region                    = var.region
  user_pool_id              = module.identidad.user_pool_ids["pasajeros"]
  cola_arn                  = module.asientos.colas["publicar-asientos"].arn
  id_fijo                   = "tiemporeallocal"
  funcion_publicar_asientos = module.publicar_asientos.lambda_function_arn
}

module "publicar_asientos" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "publicar-asientos"
  descripcion            = "Publica en el canal de cada salida los asientos que se ocupan o se liberan."
  tiempo_limite_segundos = 15
  retencion_logs_dias    = 30
  codigo = {
    bucket = aws_s3_object.publicar_asientos.bucket
    clave  = aws_s3_object.publicar_asientos.key
  }
  permisos_json = format("%s", module.tiempo_real.permisos_publicar_json)

  variables_entorno = {
    TIEMPO_REAL_URL = "http://${module.tiempo_real.dominio_http}/event"
  }
}

# En local la API usa las credenciales de prueba de la cuenta, porque no hay una tarea de ECS.
module "datos_personales" {
  source = "../../modulos/datos-personales"

  proyecto    = local.proyecto
  entorno     = local.entorno
  rol_api_arn = "arn:aws:iam::000000000000:root"
}

# La llave de la pasarela de pagos. La salida hacia Culqi ya la dan el firewall de DNS del módulo red
# y la regla de la API.
module "pagos" {
  source = "../../modulos/pagos"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  proteccion_borrado_habilitada = false
}

# El trabajador publica aquí VentaConfirmada y la cola de comprobantes dispara su Lambda.
module "ventas" {
  source = "../../modulos/mensajeria"

  proyecto = local.proyecto
  entorno  = local.entorno
  tema     = "ventas"
  colas = {
    emitir-comprobante = { tipos_evento = ["VentaConfirmada", "VentaAnulada"], visibilidad_segundos = 360 }
  }
}

# En local la Lambda corre en un contenedor de LocalStack en la red de compose: entra al PostgreSQL
# de compose con la contraseña de prueba y sin TLS, y el proveedor es el simulado.
module "documentos" {
  source = "../../modulos/documentos"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  proteccion_borrado_habilitada = false
}

module "acceso_base_emitir_comprobante" {
  source = "../../modulos/acceso-base-datos"

  proyecto = local.proyecto
  entorno  = local.entorno
  funcion  = "emitir-comprobante"
  base_datos = {
    host        = "postgres"
    resource_id = "local"
    contrasena  = "puriy_api"
  }
}

module "comprobantes" {
  source = "../../modulos/comprobantes"

  cola = module.ventas.colas["emitir-comprobante"]
  acceso_base_datos = {
    permisos_json     = module.acceso_base_emitir_comprobante.permisos_json
    variables_entorno = module.acceso_base_emitir_comprobante.variables_entorno
  }
  llave_datos = {
    alias = module.datos_personales.llave_cifrado_alias
    arn   = module.datos_personales.llave_cifrado_arn
  }
  documentos = {
    bucket_id             = module.documentos.bucket_id
    secreto_proveedor_arn = module.documentos.secreto_proveedor_arn
    permisos_emitir_json  = module.documentos.permisos_emitir_json
  }
  proveedor_caido = var.proveedor_caido
  variables_extra = {
    # LocalStack solo reconoce el bucket en el nombre del servidor si empieza con s3.
    AWS_ENDPOINT_URL_S3 = "http://s3.localhost.localstack.cloud:4566"
  }
}

module "emitir_comprobante" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "emitir-comprobante"
  descripcion            = "Emite la boleta o la factura de cada venta y la nota de crédito de cada anulación."
  memoria_mb             = 256
  tiempo_limite_segundos = 60
  retencion_logs_dias    = 30
  codigo = {
    bucket = aws_s3_object.emitir_comprobante.bucket
    clave  = aws_s3_object.emitir_comprobante.key
  }
  cola = { arn = module.ventas.colas["emitir-comprobante"].arn }
  # La política nombra el bucket y la llave nuevos; format la marca como texto desde el plan, así
  # el módulo sabe que debe crearla.
  permisos_json     = format("%s", module.comprobantes.permisos_json)
  variables_entorno = module.comprobantes.variables_entorno
}

module "cuentas" {
  source = "../../modulos/mensajeria"

  proyecto = local.proyecto
  entorno  = local.entorno
  tema     = "cuentas"
  colas = {
    vincular-compras = { tipos_evento = ["CuentaConfirmada"], visibilidad_segundos = 180 }
  }
}

module "acceso_base_vincular_compras" {
  source = "../../modulos/acceso-base-datos"

  proyecto = local.proyecto
  entorno  = local.entorno
  funcion  = "vincular-compras"
  base_datos = {
    host        = "postgres"
    resource_id = "local"
    contrasena  = "puriy_api"
  }
}

module "vinculacion" {
  source = "../../modulos/vinculacion"

  acceso_base_datos = {
    permisos_json     = module.acceso_base_vincular_compras.permisos_json
    variables_entorno = module.acceso_base_vincular_compras.variables_entorno
  }
  llave_huella = {
    alias = module.datos_personales.llave_huella_alias
    arn   = module.datos_personales.llave_huella_arn
  }
}

module "vincular_compras" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "vincular-compras"
  descripcion            = "Pasa a cada cuenta nueva las compras que su dueño hizo antes sin cuenta."
  memoria_mb             = 128
  tiempo_limite_segundos = 30
  retencion_logs_dias    = 30
  codigo = {
    bucket = aws_s3_object.vincular_compras.bucket
    clave  = aws_s3_object.vincular_compras.key
  }
  cola              = { arn = module.cuentas.colas["vincular-compras"].arn }
  permisos_json     = format("%s", module.vinculacion.permisos_json)
  variables_entorno = module.vinculacion.variables_entorno
}

# Los documentos y la Lambda vivían dentro del módulo comprobantes; se mueven sin volver a crearlos.
moved {
  from = module.comprobantes.module.documentos
  to   = module.documentos
}

moved {
  from = module.comprobantes.module.funcion
  to   = module.emitir_comprobante
}
