locals {
  proyecto      = "puriy-project"
  entorno       = "global"
  bucket_estado = "${local.proyecto}-terraform-estado"

  buckets_privados = {
    estado = aws_s3_bucket.estado.arn
  }
}
