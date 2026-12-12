locals {
  # Los archivos de cada venta van juntos, bajo ventas/<venta>/, y los boletos aparte, bajo
  # boletos/<venta>/, porque los escribe otra Lambda. Lo mismo el manifiesto de cada salida, bajo
  # salidas/<salida>/.
  prefijo_ventas  = "ventas/"
  prefijo_boletos = "boletos/"
  prefijo_salidas = "salidas/"
}

data "aws_region" "this" {}

# Lo que necesita la Lambda emitir-comprobante: subir los archivos de cada venta y leer la
# credencial del proveedor.
data "aws_iam_policy_document" "emitir" {
  statement {
    sid       = "SubirLosArchivosDeCadaVenta"
    actions   = ["s3:PutObject"]
    resources = ["${aws_s3_bucket.this.arn}/${local.prefijo_ventas}*"]
  }

  statement {
    sid       = "CifrarLosArchivosConLaLlave"
    actions   = ["kms:GenerateDataKey"]
    resources = [aws_kms_key.this.arn]

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["s3.${data.aws_region.this.region}.amazonaws.com"]
    }
  }

  statement {
    sid       = "LeerLaCredencialDelProveedor"
    actions   = ["secretsmanager:GetSecretValue"]
    resources = [aws_secretsmanager_secret.proveedor.arn]
  }

  statement {
    sid       = "DescifrarlaSoloPorSecretsManager"
    actions   = ["kms:Decrypt"]
    resources = [aws_kms_key.this.arn]

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["secretsmanager.${data.aws_region.this.region}.amazonaws.com"]
    }
  }
}

# Lo que necesita la Lambda generar-boleto: subir el PDF de cada pasajero y firmar su QR.
data "aws_iam_policy_document" "generar_boleto" {
  statement {
    sid       = "SubirLosBoletosDeCadaVenta"
    actions   = ["s3:PutObject"]
    resources = ["${aws_s3_bucket.this.arn}/${local.prefijo_boletos}*"]
  }

  statement {
    sid       = "CifrarLosBoletosConLaLlave"
    actions   = ["kms:GenerateDataKey"]
    resources = [aws_kms_key.this.arn]

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["s3.${data.aws_region.this.region}.amazonaws.com"]
    }
  }

  statement {
    sid       = "FirmarElQrDeCadaBoleto"
    actions   = ["kms:Sign"]
    resources = [aws_kms_key.firma.arn]
  }

  # El boleto lleva el nombre y el documento del pasajero, que la venta guarda cifrados.
  dynamic "statement" {
    for_each = var.llave_datos_arn == null ? [] : [var.llave_datos_arn]

    content {
      sid       = "DescifrarLosDatosDeLosPasajeros"
      actions   = ["kms:Decrypt"]
      resources = [statement.value]
    }
  }
}

# Lo que necesita la Lambda generar-manifiesto: subir el PDF de cada salida y descifrar el nombre y
# el documento de los pasajeros que embarcaron.
data "aws_iam_policy_document" "generar_manifiesto" {
  statement {
    sid       = "SubirElManifiestoDeCadaSalida"
    actions   = ["s3:PutObject"]
    resources = ["${aws_s3_bucket.this.arn}/${local.prefijo_salidas}*"]
  }

  statement {
    sid       = "CifrarElManifiestoConLaLlave"
    actions   = ["kms:GenerateDataKey"]
    resources = [aws_kms_key.this.arn]

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["s3.${data.aws_region.this.region}.amazonaws.com"]
    }
  }

  dynamic "statement" {
    for_each = var.llave_datos_arn == null ? [] : [var.llave_datos_arn]

    content {
      sid       = "DescifrarLosDatosDeLosPasajeros"
      actions   = ["kms:Decrypt"]
      resources = [statement.value]
    }
  }
}

# Lo que necesita la Lambda enviar-correo: leer los boletos y el comprobante de cada venta para
# adjuntarlos. No escribe nada.
data "aws_iam_policy_document" "leer_para_correo" {
  statement {
    sid       = "LeerLosBoletosYLosComprobantes"
    actions   = ["s3:GetObject"]
    resources = ["${aws_s3_bucket.this.arn}/${local.prefijo_boletos}*", "${aws_s3_bucket.this.arn}/${local.prefijo_ventas}*"]
  }

  statement {
    sid       = "DescifrarlosSoloPorS3"
    actions   = ["kms:Decrypt"]
    resources = [aws_kms_key.this.arn]

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["s3.${data.aws_region.this.region}.amazonaws.com"]
    }
  }
}
