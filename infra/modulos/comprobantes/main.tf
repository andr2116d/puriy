locals {
  variables_entorno = merge(var.acceso_base_datos.variables_entorno, {
    BUCKET_DOCUMENTOS      = var.documentos.bucket_id
    COLA_COMPROBANTES_URL  = var.cola.url
    LLAVE_DATOS_PERSONALES = var.llave_datos.alias
    PROVEEDOR_SECRETO      = var.documentos.secreto_proveedor_arn
    PROVEEDOR_CAIDO        = tostring(var.proveedor_caido)
    },
    var.variables_extra,
  )
}

# Los permisos de los documentos y de la base, más leer los datos cifrados de la venta.
data "aws_iam_policy_document" "permisos" {
  source_policy_documents = [var.documentos.permisos_emitir_json, var.acceso_base_datos.permisos_json]

  statement {
    sid       = "DescifrarLosDatosDeLaVenta"
    actions   = ["kms:Decrypt"]
    resources = [var.llave_datos.arn]
  }
}
