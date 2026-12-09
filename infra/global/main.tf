locals {
  proyecto          = "puriy-project"
  entorno           = "global"
  bucket_estado     = "${local.proyecto}-terraform-estado"
  bucket_artefactos = "${local.proyecto}-artefactos"

  buckets_privados = {
    estado     = aws_s3_bucket.estado.arn
    artefactos = aws_s3_bucket.artefactos.arn
  }
}
