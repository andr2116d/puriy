locals {
  nombre = "${var.proyecto}-${var.entorno}-vincular-compras"
}

# Con la huella del correo y del documento la Lambda encuentra las compras sin leer ningún dato
# personal, por eso no descifra nada. La entrada a la base la arma el módulo funcion.
data "aws_iam_policy_document" "permisos" {
  statement {
    sid       = "CalcularLaHuellaDelCorreoYDelDocumento"
    actions   = ["kms:GenerateMac"]
    resources = [var.llave_huella.arn]
  }
}
