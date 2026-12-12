locals {
  variables_entorno = merge(
    {
      BUCKET_DOCUMENTOS      = var.documentos.bucket_id
      LLAVE_DATOS_PERSONALES = var.llave_datos.alias
      CORREO_REMITENTE       = var.correo.remitente
    },
    var.correo.configuration_set_name == null ? {} : { CORREO_CONFIGURACION = var.correo.configuration_set_name },
  )
}

# Leer los boletos y el comprobante, mandar por SES y descifrar el contacto y los pasajeros. La
# entrada a la base la da el módulo funcion.
data "aws_iam_policy_document" "permisos" {
  source_policy_documents = [var.documentos.permisos_leer_json, var.correo.permisos_enviar_json]

  statement {
    sid       = "DescifrarElContactoYLosPasajeros"
    actions   = ["kms:Decrypt"]
    resources = [var.llave_datos.arn]
  }
}
