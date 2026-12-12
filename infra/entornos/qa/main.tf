locals {
  proyecto = "puriy-project"
  entorno  = "qa"
  dominio  = "qa.puriy.andr2116d.online"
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
  cidr               = "10.20.0.0/16"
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
    emitir-comprobante = module.emitir_comprobante.grupo_seguridad_id
    generar-boleto     = module.generar_boleto.grupo_seguridad_id
    recibir-aviso-pago = module.recibir_aviso_pago.grupo_seguridad_id
    conciliar-pagos    = module.conciliar_pagos.grupo_seguridad_id
    confirmar-cuenta   = module.confirmar_cuenta.grupo_seguridad_id
    vincular-compras   = module.vincular_compras.grupo_seguridad_id
    generar-manifiesto = module.generar_manifiesto.grupo_seguridad_id
    enviar-correo      = module.enviar_correo.grupo_seguridad_id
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
  rol_api_name                  = module.api.rol_tarea_name
  funcion_confirmacion_arn      = module.confirmar_cuenta.lambda_function_arn
  llave_datos_arn               = module.datos_personales.llave_cifrado_arn

  correo = {
    email_identity_arn = module.correo.email_identity_arn
    remitente          = module.correo.remitente
  }
}

# Las pruebas de carga corren en QA desde una sola máquina: un feriado de 1 800 personas manda unos
# 150 000 pedidos cada 5 minutos, y 300 compras a la vez pasan de los 10 000 intentos de apartar. Con
# los límites de prod, el WAF bloquearía o desafiaría a k6 y la prueba no mediría la API.
module "proteccion" {
  source = "../../modulos/proteccion"

  proyecto                         = local.proyecto
  entorno                          = local.entorno
  retencion_logs_dias              = 90
  limite_api_por_ip                = 300000
  limite_compras_sin_cuenta_por_ip = 20000
}

module "api" {
  source = "../../modulos/api"

  proyecto               = local.proyecto
  entorno                = local.entorno
  vpc_id                 = module.red.vpc_id
  vpc_cidr_block         = module.red.vpc_cidr_block
  subred_ids             = module.red.subred_privada_ids
  dominio                = "api.${local.dominio}"
  zona_id                = data.aws_route53_zone.puriy.zone_id
  imagen                 = "${data.aws_ecr_repository.api.repository_url}:${var.etiqueta_backend}"
  repositorio_imagen_arn = data.aws_ecr_repository.api.arn
  cpu                    = 256
  memoria_mb             = 512
  # Dos tareas sin Spot, como prod, para probar en QA que la API sigue respondiendo si una zona cae
  # o si ECS reemplaza una tarea, aunque la base y la caché sigan en una sola zona para ahorrar.
  tareas                        = 2
  tareas_maximas                = 4
  spot_habilitado               = false
  retencion_logs_dias           = 90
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
    # Con la dirección de la web se arma el enlace de pago que llega por correo a quien compra por teléfono.
    ORIGEN_WEB = "https://${local.dominio}"
    # La API firma con su rol los enlaces para bajar los boletos y los comprobantes de este bucket.
    BUCKET_DOCUMENTOS       = module.documentos.bucket_id
    LLAVE_DATOS_PERSONALES  = module.datos_personales.llave_cifrado_alias
    LLAVE_HUELLA_DOCUMENTOS = module.datos_personales.llave_huella_alias
    LLAVE_FIRMA_BOLETOS     = module.documentos.llave_firma_alias
    COGNITO_GRUPO_PASAJEROS = module.identidad.user_pool_ids["pasajeros"]
    CORREO_REMITENTE        = module.correo.remitente
    CORREO_CONFIGURACION    = module.correo.configuration_set_name
    # CloudFront y el balanceador agregan cada uno una IP al final de X-Forwarded-For; la de la
    # persona es la que queda antes de esas dos.
    PROXIES_CONFIABLES = "2"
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
    cuentas  = { tema_arn = module.cuentas.tema_arn, llave_arn = module.cuentas.llave_arn }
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
    desafio = module.proteccion.desafio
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
  retencion_logs_dias    = 90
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

  conciliacion = {
    grupo_logs_name         = module.conciliar_pagos.grupo_logs_name
    cola_errores_avisos_arn = module.avisos_pago.cola_errores_arn
  }

  funciones = {
    redimensionar-foto = {
      lambda_function_name = module.redimensionar_foto.lambda_function_name
      cola_errores_arn     = module.redimensionar_foto.cola_errores_arn
    }
    emitir-comprobante = {
      lambda_function_name = module.emitir_comprobante.lambda_function_name
      cola_errores_arn     = module.emitir_comprobante.cola_errores_arn
    }
    generar-boleto = {
      lambda_function_name = module.generar_boleto.lambda_function_name
      cola_errores_arn     = module.generar_boleto.cola_errores_arn
    }
    publicar-asientos = {
      lambda_function_name = module.publicar_asientos.lambda_function_name
      cola_errores_arn     = module.publicar_asientos.cola_errores_arn
    }
    vincular-compras = {
      lambda_function_name = module.vincular_compras.lambda_function_name
      cola_errores_arn     = module.cuentas.colas_errores_arn["vincular-compras"]
    }
    enviar-correo = {
      lambda_function_name = module.enviar_correo.lambda_function_name
      cola_errores_arn     = module.ventas.colas_errores_arn["enviar-correo"]
    }
    generar-manifiesto = {
      lambda_function_name = module.generar_manifiesto.lambda_function_name
      cola_errores_arn     = module.generar_manifiesto.cola_errores_arn
    }
    recibir-aviso-pago = {
      lambda_function_name = module.recibir_aviso_pago.lambda_function_name
      cola_errores_arn     = module.recibir_aviso_pago.cola_errores_arn
    }
    conciliar-pagos = {
      lambda_function_name = module.conciliar_pagos.lambda_function_name
      cola_errores_arn     = module.conciliar_pagos.cola_errores_arn
    }
    confirmar-cuenta = {
      lambda_function_name = module.confirmar_cuenta.lambda_function_name
      cola_errores_arn     = module.confirmar_cuenta.cola_errores_arn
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
  emisor_personal           = module.identidad.emisores["personal"]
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
  retencion_logs_dias    = 90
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
  # La Lambda de comprobantes lee el contacto y el primer pasajero de cada venta; la del boleto y la
  # del manifiesto, el nombre y el documento de cada pasajero, y la del correo, los dos.
  roles_descifrar_arns = [
    "arn:aws:iam::${var.cuenta_id}:role/${module.emitir_comprobante.rol_name}",
    "arn:aws:iam::${var.cuenta_id}:role/${module.generar_boleto.rol_name}",
    "arn:aws:iam::${var.cuenta_id}:role/${module.confirmar_cuenta.rol_name}",
    "arn:aws:iam::${var.cuenta_id}:role/${module.generar_manifiesto.rol_name}",
    "arn:aws:iam::${var.cuenta_id}:role/${module.enviar_correo.rol_name}",
  ]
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

# El trabajador publica aquí VentaConfirmada, y la cola de comprobantes y la de boletos disparan su
# Lambda.
module "ventas" {
  source = "../../modulos/mensajeria"

  proyecto = local.proyecto
  entorno  = local.entorno
  tema     = "ventas"
  colas = {
    # La visibilidad es seis veces el tiempo límite de la Lambda, como pide AWS para una cola que la
    # dispara.
    emitir-comprobante = { tipos_evento = ["VentaConfirmada", "VentaAnulada"], visibilidad_segundos = 360 }
    generar-boleto     = { tipos_evento = ["VentaConfirmada"], visibilidad_segundos = 180 }
    enviar-correo      = { tipos_evento = ["BoletoGenerado", "ComprobanteEmitido"], visibilidad_segundos = 360 }
  }
}

# Cada venta confirmada llega por la cola de ventas a la Lambda, que emite su comprobante; si SUNAT o
# el proveedor caen, las ventas siguen y los comprobantes esperan en la cola.
module "documentos" {
  source = "../../modulos/documentos"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  proteccion_borrado_habilitada = false
  llave_datos_arn               = module.datos_personales.llave_cifrado_arn
  # Al embarcar, la API verifica con esta llave la firma del QR de cada boleto.
  rol_api_arn = "arn:aws:iam::${var.cuenta_id}:role/${module.api.rol_tarea_name}"
}

module "comprobantes" {
  source = "../../modulos/comprobantes"

  cola = module.ventas.colas["emitir-comprobante"]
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
  retencion_logs_dias    = 90
  codigo = {
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/emitir-comprobante/${var.etiqueta_backend}.zip"
  }
  cola = { arn = module.ventas.colas["emitir-comprobante"].arn }
  # La política nombra el bucket y la llave nuevos; format la marca como texto desde el plan, así
  # el módulo sabe que debe crearla.
  permisos_json     = format("%s", module.comprobantes.permisos_json)
  variables_entorno = module.comprobantes.variables_entorno
  base_datos = {
    host        = module.base_datos.proxy.endpoint
    resource_id = module.base_datos.proxy.resource_id
  }
  red = {
    vpc_id     = module.red.vpc_id
    subred_ids = module.red.subred_privada_ids
  }
  proxy_grupo_seguridad_id = module.base_datos.proxy.grupo_seguridad_id
}

# Cada venta confirmada llega por su cola a la Lambda, que arma el boleto de cada pasajero con su QR
# firmado y lo deja en el bucket de documentos, junto al comprobante.
module "generar_boleto" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "generar-boleto"
  descripcion            = "Arma el boleto de cada pasajero de una venta confirmada, con su QR firmado."
  memoria_mb             = 256
  tiempo_limite_segundos = 30
  retencion_logs_dias    = 90
  codigo = {
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/generar-boleto/${var.etiqueta_backend}.zip"
  }
  cola = { arn = module.ventas.colas["generar-boleto"].arn }
  # La política nombra el bucket y las llaves nuevos; format la marca como texto desde el plan, así
  # el módulo sabe que debe crearla.
  permisos_json = format("%s", module.documentos.permisos_generar_boleto_json)
  variables_entorno = {
    BUCKET_DOCUMENTOS      = module.documentos.bucket_id
    LLAVE_DATOS_PERSONALES = module.datos_personales.llave_cifrado_alias
    LLAVE_FIRMA_BOLETOS    = module.documentos.llave_firma_alias
  }
  base_datos = {
    host        = module.base_datos.proxy.endpoint
    resource_id = module.base_datos.proxy.resource_id
  }
  red = {
    vpc_id     = module.red.vpc_id
    subred_ids = module.red.subred_privada_ids
  }
  proxy_grupo_seguridad_id = module.base_datos.proxy.grupo_seguridad_id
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

# Cada 5 minutos cierra el embarque de las salidas cuyo bus ya pasó por la última parada donde se sube,
# y guarda en el bucket de documentos el manifiesto con quienes subieron.
module "generar_manifiesto" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "generar-manifiesto"
  descripcion            = "Cierra el embarque de las salidas que ya pasaron y guarda su manifiesto."
  memoria_mb             = 256
  tiempo_limite_segundos = 120
  retencion_logs_dias    = 90
  codigo = {
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/generar-manifiesto/${var.etiqueta_backend}.zip"
  }
  # La política nombra el bucket y la llave de los datos; format la marca como texto desde el plan,
  # así el módulo sabe que debe crearla.
  permisos_json = format("%s", module.documentos.permisos_generar_manifiesto_json)
  variables_entorno = {
    BUCKET_DOCUMENTOS      = module.documentos.bucket_id
    LLAVE_DATOS_PERSONALES = module.datos_personales.llave_cifrado_alias
  }
  base_datos = {
    host        = module.base_datos.proxy.endpoint
    resource_id = module.base_datos.proxy.resource_id
  }
  red = {
    vpc_id     = module.red.vpc_id
    subred_ids = module.red.subred_privada_ids
  }
  proxy_grupo_seguridad_id = module.base_datos.proxy.grupo_seguridad_id
}

module "embarque" {
  source = "../../modulos/embarque"

  proyecto    = local.proyecto
  entorno     = local.entorno
  funcion_arn = module.generar_manifiesto.lambda_function_arn
}

module "avisos_pago" {
  source = "../../modulos/avisos-pago"

  proyecto              = local.proyecto
  entorno               = local.entorno
  funcion_conciliar_arn = module.conciliar_pagos.lambda_function_arn
  waf = {
    web_acl_arn = module.proteccion.web_acl_regional_arn
  }
  retencion_logs_dias = 90
}

module "recibir_aviso_pago" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "recibir-aviso-pago"
  descripcion            = "Atiende los avisos de la pasarela de pagos consultando el cobro antes de creerle a cada uno."
  tiempo_limite_segundos = 30
  retencion_logs_dias    = 90
  codigo = {
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/recibir-aviso-pago/${var.etiqueta_backend}.zip"
  }
  cola = { arn = module.avisos_pago.cola_avisos_arn }
  base_datos = {
    host        = module.base_datos.proxy.endpoint
    resource_id = module.base_datos.proxy.resource_id
  }
  red = {
    vpc_id     = module.red.vpc_id
    subred_ids = module.red.subred_privada_ids
  }
  proxy_grupo_seguridad_id = module.base_datos.proxy.grupo_seguridad_id
}

module "conciliar_pagos" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "conciliar-pagos"
  descripcion            = "Resuelve cada 5 minutos los pagos que siguen en curso o en revisión consultando su cobro."
  tiempo_limite_segundos = 120
  retencion_logs_dias    = 90
  codigo = {
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/conciliar-pagos/${var.etiqueta_backend}.zip"
  }
  base_datos = {
    host        = module.base_datos.proxy.endpoint
    resource_id = module.base_datos.proxy.resource_id
  }
  red = {
    vpc_id     = module.red.vpc_id
    subred_ids = module.red.subred_privada_ids
  }
  proxy_grupo_seguridad_id = module.base_datos.proxy.grupo_seguridad_id
}

# Los códigos para confirmar el correo y los de Cognito salen del dominio del entorno. El configuration
# set y los avisos de rebotes y quejas llegan con el correo de los boletos.
module "correo" {
  source = "../../modulos/correo"

  proyecto     = local.proyecto
  entorno      = local.entorno
  dominio      = local.dominio
  zona_id      = data.aws_route53_zone.puriy.zone_id
  rol_api_name = module.api.rol_tarea_name
}

module "correo_venta" {
  source = "../../modulos/correo-venta"

  documentos = {
    bucket_id          = module.documentos.bucket_id
    permisos_leer_json = module.documentos.permisos_leer_para_correo_json
  }
  correo = {
    remitente              = module.correo.remitente
    configuration_set_name = module.correo.configuration_set_name
    permisos_enviar_json   = module.correo.permisos_enviar_json
  }
  llave_datos = {
    alias = module.datos_personales.llave_cifrado_alias
    arn   = module.datos_personales.llave_cifrado_arn
  }
}

# Cuando una venta tiene sus boletos y su comprobante, manda a quien compró un correo con los PDF
# adjuntos. Recibe de a un mensaje, así no pasa del límite de envíos por segundo de SES.
module "enviar_correo" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "enviar-correo"
  descripcion            = "Manda a quien compró el correo con los boletos y el comprobante de su venta."
  memoria_mb             = 256
  tiempo_limite_segundos = 60
  retencion_logs_dias    = 90
  codigo = {
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/enviar-correo/${var.etiqueta_backend}.zip"
  }
  cola = { arn = module.ventas.colas["enviar-correo"].arn, lote = 1 }
  # La política nombra el bucket y las llaves nuevos; format la marca como texto desde el plan, así
  # el módulo sabe que debe crearla.
  permisos_json     = format("%s", module.correo_venta.permisos_json)
  variables_entorno = module.correo_venta.variables_entorno
  base_datos = {
    host        = module.base_datos.proxy.endpoint
    resource_id = module.base_datos.proxy.resource_id
  }
  red = {
    vpc_id     = module.red.vpc_id
    subred_ids = module.red.subred_privada_ids
  }
  proxy_grupo_seguridad_id = module.base_datos.proxy.grupo_seguridad_id
}

# El disparador guarda aquí CuentaConfirmada. La cola llega con quien pasa a la cuenta las compras
# hechas como invitado; mientras tanto el tema ya existe, así el evento no queda trabado.
module "cuentas" {
  source = "../../modulos/mensajeria"

  proyecto = local.proyecto
  entorno  = local.entorno
  tema     = "cuentas"
  colas = {
    # La visibilidad es seis veces el tiempo límite de la Lambda, como pide AWS para una cola que la
    # dispara.
    vincular-compras = { tipos_evento = ["CuentaConfirmada"], visibilidad_segundos = 180 }
  }
}

module "vinculacion" {
  source = "../../modulos/vinculacion"

  llave_huella = {
    alias = module.datos_personales.llave_huella_alias
    arn   = module.datos_personales.llave_huella_arn
  }
}

# Pasa a cada cuenta nueva las compras que su dueño hizo antes sin cuenta, con el mismo correo y
# documento.
module "vincular_compras" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "vincular-compras"
  descripcion            = "Pasa a cada cuenta nueva las compras que su dueño hizo antes sin cuenta."
  memoria_mb             = 128
  tiempo_limite_segundos = 30
  retencion_logs_dias    = 90
  codigo = {
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/vincular-compras/${var.etiqueta_backend}.zip"
  }
  cola = { arn = module.cuentas.colas["vincular-compras"].arn }
  # La política nombra la llave de huellas; format la marca como texto desde el plan, así el módulo
  # sabe que debe crearla.
  permisos_json     = format("%s", module.vinculacion.permisos_json)
  variables_entorno = module.vinculacion.variables_entorno
  base_datos = {
    host        = module.base_datos.proxy.endpoint
    resource_id = module.base_datos.proxy.resource_id
  }
  red = {
    vpc_id     = module.red.vpc_id
    subred_ids = module.red.subred_privada_ids
  }
  proxy_grupo_seguridad_id = module.base_datos.proxy.grupo_seguridad_id
}

# Cognito lo llama al confirmarse una cuenta de pasajero. Si la base no responde, falla y Cognito no da
# la cuenta por confirmada, así la persona puede intentarlo de nuevo.
module "confirmar_cuenta" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "confirmar-cuenta"
  descripcion            = "Crea el perfil del pasajero al confirmarse su cuenta y avisa que se confirmó."
  tiempo_limite_segundos = 5
  retencion_logs_dias    = 90
  codigo = {
    bucket = "${local.proyecto}-artefactos-${var.cuenta_id}"
    clave  = "lambdas/confirmar-cuenta/${var.etiqueta_backend}.zip"
  }
  # La política nombra la llave nueva; format la marca como texto desde el plan, así el módulo sabe
  # que debe crearla.
  permisos_json = format("%s", module.identidad.permisos_confirmacion_json)

  variables_entorno = {
    LLAVE_DATOS_PERSONALES = module.datos_personales.llave_cifrado_alias
  }
  base_datos = {
    host        = module.base_datos.proxy.endpoint
    resource_id = module.base_datos.proxy.resource_id
  }
  red = {
    vpc_id     = module.red.vpc_id
    subred_ids = module.red.subred_privada_ids
  }
  proxy_grupo_seguridad_id = module.base_datos.proxy.grupo_seguridad_id
  invocadores = {
    cognito = {
      servicio   = "cognito-idp.amazonaws.com"
      origen_arn = module.identidad.user_pool_arns["pasajeros"]
    }
  }
}

# Cada Lambda que entra a la base tiene ahora su propio grupo, que crea el módulo funcion; los que
# existían pasan a su Lambda sin volver a crearse.
moved {
  from = module.comprobantes.aws_security_group.this[0]
  to   = module.emitir_comprobante.aws_security_group.this[0]
}

moved {
  from = module.comprobantes.aws_vpc_security_group_egress_rule.https[0]
  to   = module.emitir_comprobante.aws_vpc_security_group_egress_rule.https[0]
}

moved {
  from = module.comprobantes.aws_vpc_security_group_egress_rule.proxy[0]
  to   = module.emitir_comprobante.aws_vpc_security_group_egress_rule.proxy[0]
}

moved {
  from = module.vinculacion.aws_security_group.this[0]
  to   = module.vincular_compras.aws_security_group.this[0]
}

moved {
  from = module.vinculacion.aws_vpc_security_group_egress_rule.https[0]
  to   = module.vincular_compras.aws_vpc_security_group_egress_rule.https[0]
}

moved {
  from = module.vinculacion.aws_vpc_security_group_egress_rule.proxy[0]
  to   = module.vincular_compras.aws_vpc_security_group_egress_rule.proxy[0]
}

moved {
  from = module.identidad.aws_security_group.confirmacion[0]
  to   = module.confirmar_cuenta.aws_security_group.this[0]
}

moved {
  from = module.identidad.aws_vpc_security_group_egress_rule.confirmacion_https[0]
  to   = module.confirmar_cuenta.aws_vpc_security_group_egress_rule.https[0]
}

moved {
  from = module.identidad.aws_vpc_security_group_egress_rule.confirmacion_proxy[0]
  to   = module.confirmar_cuenta.aws_vpc_security_group_egress_rule.proxy[0]
}

moved {
  from = module.avisos_pago.aws_security_group.this[0]
  to   = module.recibir_aviso_pago.aws_security_group.this[0]
}

moved {
  from = module.avisos_pago.aws_vpc_security_group_egress_rule.https[0]
  to   = module.recibir_aviso_pago.aws_vpc_security_group_egress_rule.https[0]
}

moved {
  from = module.avisos_pago.aws_vpc_security_group_egress_rule.proxy[0]
  to   = module.recibir_aviso_pago.aws_vpc_security_group_egress_rule.proxy[0]
}
