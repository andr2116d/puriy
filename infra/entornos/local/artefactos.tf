# En AWS el bucket de artefactos vive en global y el pipeline sube los zips. En local no hay global,
# así que el entorno crea el bucket y sube el zip que compila Docker Compose. La clave lleva el hash
# del zip para que la función se actualice cuando cambia el código.
#trivy:ignore:AVD-AWS-0089 solo existe en LocalStack y no tiene a quién entregar logs de acceso
#trivy:ignore:AVD-AWS-0132 solo existe en LocalStack, donde no hay una llave propia que cuidar
resource "aws_s3_bucket" "artefactos" {
  #checkov:skip=CKV_AWS_18:solo existe en LocalStack para guardar el zip local
  #checkov:skip=CKV_AWS_144:solo existe en LocalStack para guardar el zip local
  #checkov:skip=CKV_AWS_145:solo existe en LocalStack para guardar el zip local
  #checkov:skip=CKV2_AWS_61:solo existe en LocalStack para guardar el zip local
  #checkov:skip=CKV2_AWS_62:solo existe en LocalStack para guardar el zip local
  bucket        = "${local.proyecto}-artefactos"
  force_destroy = true

  tags = {
    Name = "${local.proyecto}-artefactos"
  }
}

resource "aws_s3_bucket_public_access_block" "artefactos" {
  bucket                  = aws_s3_bucket.artefactos.id
  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_s3_bucket_versioning" "artefactos" {
  bucket = aws_s3_bucket.artefactos.id

  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_object" "redimensionar_foto" {
  bucket = aws_s3_bucket.artefactos.id
  key    = "lambdas/redimensionar-foto/${filemd5("${var.carpeta_funciones}/redimensionar-foto.zip")}.zip"
  source = "${var.carpeta_funciones}/redimensionar-foto.zip"
}

resource "aws_s3_object" "publicar_asientos" {
  bucket = aws_s3_bucket.artefactos.id
  key    = "lambdas/publicar-asientos/${filemd5("${var.carpeta_funciones}/publicar-asientos.zip")}.zip"
  source = "${var.carpeta_funciones}/publicar-asientos.zip"
}

resource "aws_s3_object" "emitir_comprobante" {
  bucket = aws_s3_bucket.artefactos.id
  key    = "lambdas/emitir-comprobante/${filemd5("${var.carpeta_funciones}/emitir-comprobante.zip")}.zip"
  source = "${var.carpeta_funciones}/emitir-comprobante.zip"
}

resource "aws_s3_object" "generar_boleto" {
  bucket = aws_s3_bucket.artefactos.id
  key    = "lambdas/generar-boleto/${filemd5("${var.carpeta_funciones}/generar-boleto.zip")}.zip"
  source = "${var.carpeta_funciones}/generar-boleto.zip"
}

resource "aws_s3_object" "enviar_correo" {
  bucket = aws_s3_bucket.artefactos.id
  key    = "lambdas/enviar-correo/${filemd5("${var.carpeta_funciones}/enviar-correo.zip")}.zip"
  source = "${var.carpeta_funciones}/enviar-correo.zip"
}

resource "aws_s3_object" "generar_manifiesto" {
  bucket = aws_s3_bucket.artefactos.id
  key    = "lambdas/generar-manifiesto/${filemd5("${var.carpeta_funciones}/generar-manifiesto.zip")}.zip"
  source = "${var.carpeta_funciones}/generar-manifiesto.zip"
}

resource "aws_s3_object" "recibir_aviso_pago" {
  bucket = aws_s3_bucket.artefactos.id
  key    = "lambdas/recibir-aviso-pago/${filemd5("${var.carpeta_funciones}/recibir-aviso-pago.zip")}.zip"
  source = "${var.carpeta_funciones}/recibir-aviso-pago.zip"
}

resource "aws_s3_object" "conciliar_pagos" {
  bucket = aws_s3_bucket.artefactos.id
  key    = "lambdas/conciliar-pagos/${filemd5("${var.carpeta_funciones}/conciliar-pagos.zip")}.zip"
  source = "${var.carpeta_funciones}/conciliar-pagos.zip"
}

resource "aws_s3_object" "confirmar_cuenta" {
  bucket = aws_s3_bucket.artefactos.id
  key    = "lambdas/confirmar-cuenta/${filemd5("${var.carpeta_funciones}/confirmar-cuenta.zip")}.zip"
  source = "${var.carpeta_funciones}/confirmar-cuenta.zip"
}

resource "aws_s3_object" "vincular_compras" {
  bucket = aws_s3_bucket.artefactos.id
  key    = "lambdas/vincular-compras/${filemd5("${var.carpeta_funciones}/vincular-compras.zip")}.zip"
  source = "${var.carpeta_funciones}/vincular-compras.zip"
}
