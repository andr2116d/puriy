locals {
  nombre = "${var.proyecto}-${var.entorno}-emitir-comprobante"
  variables_entorno = merge({
    BUCKET_DOCUMENTOS      = var.documentos.bucket_id
    COLA_COMPROBANTES_URL  = var.cola.url
    LLAVE_DATOS_PERSONALES = var.llave_datos.alias
    PROVEEDOR_SECRETO      = var.documentos.secreto_proveedor_arn
    PROVEEDOR_CAIDO        = tostring(var.proveedor_caido)
    },
    var.variables_extra,
  )
}

# Los permisos de los documentos, más leer los datos cifrados de la venta. La entrada a la base la da
# el módulo funcion.
data "aws_iam_policy_document" "permisos" {
  source_policy_documents = [var.documentos.permisos_emitir_json]

  statement {
    sid       = "DescifrarLosDatosDeLaVenta"
    actions   = ["kms:Decrypt"]
    resources = [var.llave_datos.arn]
  }
}
