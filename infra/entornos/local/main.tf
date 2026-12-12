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

  funcion_confirmacion_arn = module.confirmar_cuenta.lambda_function_arn
  llave_datos_arn          = module.datos_personales.llave_cifrado_arn
  correo = {
    email_identity_arn = aws_ses_email_identity.remitente.arn
    remitente          = aws_ses_email_identity.remitente.email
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

  proyecto     = local.proyecto
  entorno      = local.entorno
  region       = var.region
  user_pool_id = module.identidad.user_pool_ids["pasajeros"]
  # LocalStack firma los tokens con su propia dirección, la misma que la API lee en compose.yaml.
  emisor_personal           = "http://localhost.localstack.cloud:4566/${module.identidad.user_pool_ids["personal"]}"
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

# El trabajador publica aquí VentaConfirmada, y la cola de comprobantes y la de boletos disparan su
# Lambda.
module "ventas" {
  source = "../../modulos/mensajeria"

  proyecto = local.proyecto
  entorno  = local.entorno
  tema     = "ventas"
  colas = {
    emitir-comprobante = { tipos_evento = ["VentaConfirmada", "VentaAnulada"], visibilidad_segundos = 360 }
    generar-boleto     = { tipos_evento = ["VentaConfirmada"], visibilidad_segundos = 180 }
    enviar-correo      = { tipos_evento = ["BoletoGenerado", "ComprobanteEmitido"], visibilidad_segundos = 360 }
  }
}

# En local la Lambda corre en un contenedor de LocalStack en la red de compose: entra al PostgreSQL
# de compose con la contraseña de prueba y sin TLS, y el proveedor es el simulado.
module "documentos" {
  source = "../../modulos/documentos"

  proyecto                      = local.proyecto
  entorno                       = local.entorno
  proteccion_borrado_habilitada = false
  llave_datos_arn               = module.datos_personales.llave_cifrado_arn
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
  base_datos = {
    host        = "postgres"
    resource_id = "local"
    contrasena  = "puriy_api"
  }
}

# Cada venta confirmada llega por su cola a la Lambda, que arma el boleto de cada pasajero con su QR
# firmado y lo deja en el bucket de documentos.
module "generar_boleto" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "generar-boleto"
  descripcion            = "Arma el boleto de cada pasajero de una venta confirmada, con su QR firmado."
  memoria_mb             = 256
  tiempo_limite_segundos = 30
  retencion_logs_dias    = 30
  codigo = {
    bucket = aws_s3_object.generar_boleto.bucket
    clave  = aws_s3_object.generar_boleto.key
  }
  cola          = { arn = module.ventas.colas["generar-boleto"].arn }
  permisos_json = format("%s", module.documentos.permisos_generar_boleto_json)
  variables_entorno = {
    BUCKET_DOCUMENTOS      = module.documentos.bucket_id
    LLAVE_DATOS_PERSONALES = module.datos_personales.llave_cifrado_alias
    LLAVE_FIRMA_BOLETOS    = module.documentos.llave_firma_alias
    # LocalStack solo reconoce el bucket en el nombre del servidor si empieza con s3.
    AWS_ENDPOINT_URL_S3 = "http://s3.localhost.localstack.cloud:4566"
  }
  base_datos = {
    host        = "postgres"
    resource_id = "local"
    contrasena  = "puriy_api"
  }
}

# Cierra los embarques de las salidas que ya pasaron y guarda su manifiesto. En LocalStack el horario
# dispara una sola vez, así que para probarla otra vez se invoca a mano.
module "generar_manifiesto" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "generar-manifiesto"
  descripcion            = "Cierra el embarque de las salidas que ya pasaron y guarda su manifiesto."
  memoria_mb             = 256
  tiempo_limite_segundos = 120
  retencion_logs_dias    = 30
  codigo = {
    bucket = aws_s3_object.generar_manifiesto.bucket
    clave  = aws_s3_object.generar_manifiesto.key
  }
  permisos_json = format("%s", module.documentos.permisos_generar_manifiesto_json)
  variables_entorno = {
    BUCKET_DOCUMENTOS      = module.documentos.bucket_id
    LLAVE_DATOS_PERSONALES = module.datos_personales.llave_cifrado_alias
  }
  base_datos = {
    host        = "postgres"
    resource_id = "local"
    contrasena  = "puriy_api"
  }
}

module "embarque" {
  source = "../../modulos/embarque"

  proyecto    = local.proyecto
  entorno     = local.entorno
  funcion_arn = module.generar_manifiesto.lambda_function_arn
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

module "avisos_pago" {
  source = "../../modulos/avisos-pago"

  proyecto              = local.proyecto
  entorno               = local.entorno
  funcion_conciliar_arn = module.conciliar_pagos.lambda_function_arn
  retencion_logs_dias   = 30
}

module "recibir_aviso_pago" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "recibir-aviso-pago"
  descripcion            = "Atiende los avisos de la pasarela de pagos consultando el cobro antes de creerle a cada uno."
  tiempo_limite_segundos = 30
  retencion_logs_dias    = 30
  codigo = {
    bucket = aws_s3_object.recibir_aviso_pago.bucket
    clave  = aws_s3_object.recibir_aviso_pago.key
  }
  cola              = { arn = module.avisos_pago.cola_avisos_arn }
  variables_entorno = { PASARELA_CONSULTA = var.pasarela_consulta }
  base_datos = {
    host        = "postgres"
    resource_id = "local"
    contrasena  = "puriy_api"
  }
}

module "conciliar_pagos" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "conciliar-pagos"
  descripcion            = "Resuelve cada 5 minutos los pagos que siguen en curso o en revisión consultando su cobro."
  tiempo_limite_segundos = 120
  retencion_logs_dias    = 30
  codigo = {
    bucket = aws_s3_object.conciliar_pagos.bucket
    clave  = aws_s3_object.conciliar_pagos.key
  }
  variables_entorno = { PASARELA_CONSULTA = var.pasarela_consulta }
  base_datos = {
    host        = "postgres"
    resource_id = "local"
    contrasena  = "puriy_api"
  }
}

# En local solo se verifica la dirección que manda, con la versión 1 de SES: la identidad de dominio
# de la versión 2 lleva etiquetas, y LocalStack no deja leerlas sin el ID de la cuenta, que este
# provider no pide porque con él las etiquetas de S3 van a un servidor que no existe. Las dos
# versiones comparten las identidades, y los correos quedan en /_aws/ses.
resource "aws_ses_email_identity" "remitente" {
  email = "no-reply@puriy.local"
}

data "aws_iam_policy_document" "mandar_correos" {
  statement {
    sid       = "MandarComoNoReply"
    actions   = ["ses:SendEmail"]
    resources = [aws_ses_email_identity.remitente.arn]
  }
}

module "correo_venta" {
  source = "../../modulos/correo-venta"

  documentos = {
    bucket_id          = module.documentos.bucket_id
    permisos_leer_json = module.documentos.permisos_leer_para_correo_json
  }
  correo = {
    remitente            = aws_ses_email_identity.remitente.email
    permisos_enviar_json = data.aws_iam_policy_document.mandar_correos.json
  }
  llave_datos = {
    alias = module.datos_personales.llave_cifrado_alias
    arn   = module.datos_personales.llave_cifrado_arn
  }
}

# Manda el correo de cada venta. En local no sale de la máquina: LocalStack lo guarda en /_aws/ses.
module "enviar_correo" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "enviar-correo"
  descripcion            = "Manda a quien compró el correo con los boletos y el comprobante de su venta."
  memoria_mb             = 256
  tiempo_limite_segundos = 60
  retencion_logs_dias    = 30
  codigo = {
    bucket = aws_s3_object.enviar_correo.bucket
    clave  = aws_s3_object.enviar_correo.key
  }
  cola          = { arn = module.ventas.colas["enviar-correo"].arn, lote = 1 }
  permisos_json = format("%s", module.correo_venta.permisos_json)
  variables_entorno = merge(module.correo_venta.variables_entorno, {
    # LocalStack solo reconoce el bucket en el nombre del servidor si empieza con s3.
    AWS_ENDPOINT_URL_S3 = "http://s3.localhost.localstack.cloud:4566"
  })
  base_datos = {
    host        = "postgres"
    resource_id = "local"
    contrasena  = "puriy_api"
  }
}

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
  retencion_logs_dias    = 30
  codigo = {
    bucket = aws_s3_object.vincular_compras.bucket
    clave  = aws_s3_object.vincular_compras.key
  }
  cola = { arn = module.cuentas.colas["vincular-compras"].arn }
  # La política nombra la llave de huellas; format la marca como texto desde el plan, así el módulo
  # sabe que debe crearla.
  permisos_json     = format("%s", module.vinculacion.permisos_json)
  variables_entorno = module.vinculacion.variables_entorno
  base_datos = {
    host        = "postgres"
    resource_id = "local"
    contrasena  = "puriy_api"
  }
}

module "confirmar_cuenta" {
  source = "../../modulos/funcion"

  proyecto               = local.proyecto
  entorno                = local.entorno
  nombre                 = "confirmar-cuenta"
  descripcion            = "Crea el perfil del pasajero al confirmarse su cuenta y avisa que se confirmó."
  tiempo_limite_segundos = 5
  retencion_logs_dias    = 30
  codigo = {
    bucket = aws_s3_object.confirmar_cuenta.bucket
    clave  = aws_s3_object.confirmar_cuenta.key
  }
  permisos_json = format("%s", module.identidad.permisos_confirmacion_json)
  variables_entorno = {
    LLAVE_DATOS_PERSONALES = module.datos_personales.llave_cifrado_alias
  }
  base_datos = {
    host        = "postgres"
    resource_id = "local"
    contrasena  = "puriy_api"
  }
  invocadores = {
    cognito = {
      servicio   = "cognito-idp.amazonaws.com"
      origen_arn = module.identidad.user_pool_arns["pasajeros"]
    }
  }
}
