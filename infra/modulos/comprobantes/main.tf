locals {
  nombre = "${var.proyecto}-${var.entorno}-emitir-comprobante"
  variables_entorno = merge({
    BASE_DATOS_HOST        = var.base_datos.host
    BASE_DATOS_NOMBRE      = var.base_datos.nombre
    BASE_DATOS_USUARIO     = var.base_datos.usuario
    BASE_DATOS_TLS         = var.base_datos.contrasena == "" ? "true" : "false"
    BUCKET_DOCUMENTOS      = var.documentos.bucket_id
    COLA_COMPROBANTES_URL  = var.cola.url
    LLAVE_DATOS_PERSONALES = var.llave_datos.alias
    PROVEEDOR_SECRETO      = var.documentos.secreto_proveedor_arn
    PROVEEDOR_CAIDO        = tostring(var.proveedor_caido)
    },
    # Solo en local: en AWS se entra con un token de IAM.
    var.base_datos.contrasena == "" ? {} : { BASE_DATOS_CONTRASENA = var.base_datos.contrasena },
    var.variables_extra,
  )
}

data "aws_caller_identity" "this" {}

data "aws_region" "this" {}

# Los permisos de los documentos, más leer los datos cifrados de la venta y entrar a la base.
data "aws_iam_policy_document" "permisos" {
  source_policy_documents = [var.documentos.permisos_emitir_json]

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
