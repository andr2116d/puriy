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

  proyecto              = local.proyecto
  entorno               = local.entorno
  vpc_id                = module.red.vpc_id
  subred_ids            = module.red.subred_datos_ids
  grupos_permitidos_ids = { api = module.api.grupo_seguridad_tareas_id }
  clientes_proxy_ids = {
    emitir-comprobante = module.acceso_base_emitir_comprobante.grupo_seguridad_id
    vincular-compras   = module.acceso_base_vincular_compras.grupo_seguridad_id
  }
  clase_instancia               = "db.t4g.micro"
  almacenamiento_gb             = 20
  retencion_respaldos_dias      = 7
  multi_az                      = false
  proteccion_borrado_habilitada = false
}

module "cache" {
  source = "../../modulos/cache"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  proteccion_borrado_habilitada = false
  vpc_id                        = module.red.vpc_id
  subred_ids                    = module.red.subred_datos_ids
  grupos_permitidos_ids         = { api = module.api.grupo_seguridad_tareas_id }
  tipo_nodo                     = "cache.t4g.micro"
  nodos                         = 1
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
  imagen                        = "${data.aws_ecr_repository.api.repository_url}:${var.etiqueta_backend}"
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
    BUCKET_MEDIOS             = module.medios.bucket_id
    ORIGEN_FOTOS              = module.medios.origen_fotos
    LLAVE_DATOS_PERSONALES    = module.datos_personales.llave_cifrado_alias
    LLAVE_HUELLA_DOCUMENTOS   = module.datos_personales.llave_huella_alias
    # Prod no la tiene: ahí nadie puede cargar las rutas de ejemplo.
    DATOS_DE_EJEMPLO = "true"
  }

  cache = {
    direccion          = module.cache.direccion
    puerto             = module.cache.puerto
    secreto_arn        = module.cache.secreto_arn
    llave_arn          = module.cache.llave_arn
    grupo_seguridad_id = module.cache.grupo_seguridad_id
  }

  temas_eventos = {
    salidas  = { tema_arn = module.salidas.tema_arn, llave_arn = module.salidas.llave_arn }
    asientos = { tema_arn = module.asientos.tema_arn, llave_arn = module.asientos.llave_arn }
    ventas   = { tema_arn = module.ventas.tema_arn, llave_arn = module.ventas.llave_arn }
  }
}

module "frontend" {
  source = "../../modulos/frontend"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  proteccion_borrado_habilitada = false
  dominio                       = local.dominio
  zona_id                       = data.aws_route53_zone.puriy.zone_id
  web_acl_arn                   = module.proteccion.web_acl_arn
  vpc_id                        = module.red.vpc_id
  balanceador_arn               = module.api.balanceador_arn
  dominio_api                   = module.api.certificado_domain_name

  # La web muestra las fotos desde su CloudFront y sube los originales directo al bucket.
  origenes_imagenes = [module.medios.origen_fotos]
  origenes_subida   = [module.medios.origen_subida]

  configuracion = {
    cognito = {
      region            = var.region
      cliente_pasajeros = module.identidad.cliente_ids["pasajeros"]
      cliente_personal  = module.identidad.cliente_ids["personal"]
    }
    tiempo_real = {
      host    = module.tiempo_real.dominio_http
      dominio = module.tiempo_real.dominio_tiempo_real
    }
    desafio = {
      url    = module.proteccion.integracion_url
      origen = module.proteccion.integracion_origen
    }
  }
}

module "medios" {
  source = "../../modulos/medios"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  proteccion_borrado_habilitada = false
  web_acl_arn                   = module.proteccion.web_acl_arn
  funcion_redimensionar_arn     = module.redimensionar_foto.lambda_function_arn
  rol_subida_name               = module.api.rol_tarea_name
  origenes_permitidos           = ["https://${local.dominio}"]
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
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/redimensionar-foto/${var.etiqueta_backend}.zip"
  }
  # La política se conoce recién al aplicar, porque nombra el bucket y la llave nuevos; format la
  # marca como texto desde el plan, así el módulo sabe que debe crearla.
  permisos_json = format("%s", module.medios.permisos_redimensionar_json)

  variables_entorno = {
    BUCKET_MEDIOS = module.medios.bucket_id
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

# Alarmas, tablero y trazas de la operación. El tema de alarmas queda sin suscriptores: se le
# suscribe a mano un correo o un chat, porque el pipeline solo puede suscribir colas.
module "observacion" {
  source = "../../modulos/observacion"

  proyecto                    = local.proyecto
  entorno                     = local.entorno
  balanceador_arn             = module.api.balanceador_arn
  ecs_cluster_name            = module.api.ecs_cluster_name
  ecs_service_name            = module.api.ecs_service_name
  ecs_service_trabajador_name = module.api.ecs_service_trabajador_name
  grupo_logs_api_name         = module.api.grupo_logs_name
  cola_comprobantes_arn       = module.ventas.colas["emitir-comprobante"].arn

  funciones = {
    redimensionar-foto = {
      lambda_function_name = module.redimensionar_foto.lambda_function_name
      cola_errores_arn     = module.redimensionar_foto.cola_errores_arn
    }
    vincular-compras = {
      lambda_function_name = module.vincular_compras.lambda_function_name
      cola_errores_arn     = module.cuentas.colas_errores_arn["vincular-compras"]
    }
  }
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
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/publicar-asientos/${var.etiqueta_backend}.zip"
  }
  permisos_json = format("%s", module.tiempo_real.permisos_publicar_json)

  variables_entorno = {
    TIEMPO_REAL_URL = "https://${module.tiempo_real.dominio_http}/event"
  }
}

# Los datos de los pasajeros se cifran antes de llegar a la base, y solo la API puede leerlos.
module "datos_personales" {
  source = "../../modulos/datos-personales"

  proyecto    = local.proyecto
  entorno     = local.entorno
  rol_api_arn = "arn:aws:iam::${var.cuenta_id}:role/${module.api.rol_tarea_name}"
  # La Lambda de comprobantes lee el contacto y el primer pasajero de cada venta.
  roles_descifrar_arns = ["arn:aws:iam::${var.cuenta_id}:role/${module.emitir_comprobante.rol_name}"]
  # La Lambda de vinculación busca las compras por la huella del correo y del documento.
  roles_huella_arns = ["arn:aws:iam::${var.cuenta_id}:role/${module.vincular_compras.rol_name}"]
}

# La llave de la pasarela de pagos. La salida hacia Culqi ya la dan el firewall de DNS del módulo red
# y la regla de la API.
module "pagos" {
  source = "../../modulos/pagos"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  proteccion_borrado_habilitada = false
  rol_api_name                  = module.api.rol_tarea_name
}

# El trabajador publica aquí VentaConfirmada. Las colas llegan con quienes generan el boleto y el
# comprobante; mientras tanto el tema ya existe, así el evento no queda trabado.
module "ventas" {
  source = "../../modulos/mensajeria"

  proyecto = local.proyecto
  entorno  = local.entorno
  tema     = "ventas"
  colas = {
    # La visibilidad es seis veces el tiempo límite de la Lambda, como pide AWS para una cola que la
    # dispara.
    emitir-comprobante = { tipos_evento = ["VentaConfirmada", "VentaAnulada"], visibilidad_segundos = 360 }
  }
}

# Cada venta confirmada llega por la cola de ventas a la Lambda, que emite su comprobante; si SUNAT o
# el proveedor caen, las ventas siguen y los comprobantes esperan en la cola.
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
    host               = module.base_datos.proxy.endpoint
    resource_id        = module.base_datos.proxy.resource_id
    grupo_seguridad_id = module.base_datos.proxy.grupo_seguridad_id
  }
  red = {
    vpc_id = module.red.vpc_id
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
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/emitir-comprobante/${var.etiqueta_backend}.zip"
  }
  cola = { arn = module.ventas.colas["emitir-comprobante"].arn }
  # La política nombra el bucket y la llave nuevos; format la marca como texto desde el plan, así
  # el módulo sabe que debe crearla.
  permisos_json     = format("%s", module.comprobantes.permisos_json)
  variables_entorno = module.comprobantes.variables_entorno
  red = {
    subred_ids         = module.red.subred_privada_ids
    grupo_seguridad_id = module.acceso_base_emitir_comprobante.grupo_seguridad_id
  }
}

# CuentaConfirmada llega aquí cuando alguien crea su cuenta; la cola dispara la Lambda que le pasa
# las compras que hizo antes sin cuenta con el mismo correo y documento.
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
    host               = module.base_datos.proxy.endpoint
    resource_id        = module.base_datos.proxy.resource_id
    grupo_seguridad_id = module.base_datos.proxy.grupo_seguridad_id
  }
  red = {
    vpc_id = module.red.vpc_id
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
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/vincular-compras/${var.etiqueta_backend}.zip"
  }
  cola              = { arn = module.cuentas.colas["vincular-compras"].arn }
  permisos_json     = format("%s", module.vinculacion.permisos_json)
  variables_entorno = module.vinculacion.variables_entorno
  red = {
    subred_ids         = module.red.subred_privada_ids
    grupo_seguridad_id = module.acceso_base_vincular_compras.grupo_seguridad_id
  }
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

# La salida a la base de la Lambda pasó al módulo que comparten las Lambdas que entran a PostgreSQL.
moved {
  from = module.comprobantes.aws_security_group.this
  to   = module.acceso_base_emitir_comprobante.aws_security_group.this
}

moved {
  from = module.comprobantes.aws_vpc_security_group_egress_rule.https
  to   = module.acceso_base_emitir_comprobante.aws_vpc_security_group_egress_rule.https
}

moved {
  from = module.comprobantes.aws_vpc_security_group_egress_rule.proxy
  to   = module.acceso_base_emitir_comprobante.aws_vpc_security_group_egress_rule.proxy
}

# Cierra el embarque de cada salida 10 minutos después de que sale el bus. La función recibe el aviso del
# horario; los horarios de cada salida los crea la API, y este módulo le deja el grupo y el rol.
module "generar_manifiesto" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "generar-manifiesto"
  descripcion            = "Cierra el embarque de una salida cuando EventBridge Scheduler lo programa."
  tiempo_limite_segundos = 60
  retencion_logs_dias    = 30
  codigo = {
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/generar-manifiesto/${var.etiqueta_backend}.zip"
  }
}

module "embarque" {
  source = "../../modulos/embarque"

  proyecto    = local.proyecto
  entorno     = local.entorno
  funcion_arn = module.generar_manifiesto.lambda_function_arn
}