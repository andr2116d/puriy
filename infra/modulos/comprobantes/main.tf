locals {
  nombre = "${var.proyecto}-${var.entorno}-emitir-comprobante"
  variables_entorno = merge({
    BASE_DATOS_HOST        = var.base_datos.host
    BASE_DATOS_NOMBRE      = var.base_datos.nombre
    BASE_DATOS_USUARIO     = var.base_datos.usuario
    BASE_DATOS_TLS         = var.base_datos.contrasena == "" ? "true" : "false"
    BUCKET_DOCUMENTOS      = module.documentos.bucket_id
    COLA_COMPROBANTES_URL  = var.cola.url
    LLAVE_DATOS_PERSONALES = var.llave_datos.alias
    PROVEEDOR_SECRETO      = module.documentos.secreto_proveedor_arn
    PROVEEDOR_CAIDO        = tostring(var.proveedor_caido)
    },
    # Solo en local: en AWS se entra con un token de IAM.
    var.base_datos.contrasena == "" ? {} : { BASE_DATOS_CONTRASENA = var.base_datos.contrasena },
    var.variables_extra,
  )
}

data "aws_caller_identity" "this" {}

data "aws_region" "this" {}

module "documentos" {
  source = "../documentos"

  proyecto                      = var.proyecto
  entorno                       = var.entorno
  proteccion_borrado_habilitada = var.proteccion_borrado_habilitada
}

# Los permisos de los documentos, más leer los datos cifrados de la venta y entrar a la base.
data "aws_iam_policy_document" "permisos" {
  source_policy_documents = [module.documentos.permisos_emitir_json]

  statement {
    sid       = "DescifrarLosDatosDeLaVenta"
    actions   = ["kms:Decrypt"]
    resources = [var.llave_datos.arn]
  }

  statement {
    sid       = "EntrarALaBaseComoPuriyApi"
    actions   = ["rds-db:connect"]
    resources = ["arn:aws:rds-db:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:dbuser:${var.base_datos.resource_id}/${var.base_datos.usuario}"]
  }
}

module "funcion" {
  source = "../funcion"

  proyecto               = var.proyecto
  entorno                = var.entorno
  nombre                 = "emitir-comprobante"
  descripcion            = "Emite la boleta o la factura de cada venta y la nota de crédito de cada anulación."
  memoria_mb             = 256
  tiempo_limite_segundos = 60
  retencion_logs_dias    = var.retencion_logs_dias
  codigo                 = var.codigo
  cola                   = { arn = var.cola.arn }
  # La política nombra el bucket y la llave nuevos; format la marca como texto desde el plan, así
  # el módulo sabe que debe crearla.
  permisos_json     = format("%s", data.aws_iam_policy_document.permisos.json)
  variables_entorno = local.variables_entorno
  red               = var.red == null ? null : { subred_ids = var.red.subred_ids, grupo_seguridad_id = aws_security_group.this[0].id }
}
