# Los QR de los boletos se firman con esta llave. Es de curva elíptica, así la firma es corta y el
# QR sigue siendo fácil de leer, y solo sirve para firmar y verificar: la clave privada nunca sale
# de KMS.
data "aws_iam_policy_document" "llave_firma" {
  #checkov:skip=CKV_AWS_109:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_111:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_356:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso

  statement {
    sid       = "CuentaAdministraLaLlave"
    actions   = ["kms:*"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${data.aws_caller_identity.this.account_id}:root"]
    }
  }

  # Al embarcar, la API verifica la firma del QR antes de buscar el boleto.
  dynamic "statement" {
    for_each = var.rol_api_arn == null ? [] : [var.rol_api_arn]

    content {
      sid       = "LaApiVerificaLosBoletos"
      actions   = ["kms:Verify"]
      resources = ["*"]

      principals {
        type        = "AWS"
        identifiers = [statement.value]
      }
    }
  }
}

resource "aws_kms_key" "firma" {
  #checkov:skip=CKV_AWS_7:las llaves asimétricas no admiten rotación automática
  description              = "Firma el QR de los boletos de ${local.nombre}."
  customer_master_key_spec = "ECC_NIST_P256"
  key_usage                = "SIGN_VERIFY"
  deletion_window_in_days  = 30
  policy                   = data.aws_iam_policy_document.llave_firma.json

  tags = {
    Name = "${local.nombre}-firma"
  }
}

resource "aws_kms_alias" "firma" {
  name          = "alias/${local.nombre}-firma"
  target_key_id = aws_kms_key.firma.key_id
}
