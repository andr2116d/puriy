locals {
  variables_entorno = merge(var.acceso_base_datos.variables_entorno, {
    LLAVE_HUELLA = var.llave_huella.alias
  }, var.variables_extra)
}

# Con la huella del correo y del documento la Lambda encuentra las compras sin leer ningún dato
# personal, por eso no descifra nada.
data "aws_iam_policy_document" "permisos" {
  source_policy_documents = [var.acceso_base_datos.permisos_json]

  statement {
    sid       = "CalcularLaHuellaDelCorreoYDelDocumento"
    actions   = ["kms:GenerateMac"]
    resources = [var.llave_huella.arn]
  }
}
