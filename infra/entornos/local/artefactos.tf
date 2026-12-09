# En AWS el bucket de artefactos vive en global y el pipeline sube los zips. En local no hay global,
# así que el entorno crea el bucket y sube el zip que compila Docker Compose. La clave lleva el hash
# del zip para que la función se actualice cuando cambia el código.
resource "aws_s3_bucket" "artefactos" {
  #checkov:skip=CKV_AWS_18:solo existe en LocalStack para guardar el zip local
  #checkov:skip=CKV_AWS_21:solo existe en LocalStack para guardar el zip local
  #checkov:skip=CKV_AWS_144:solo existe en LocalStack para guardar el zip local
  #checkov:skip=CKV_AWS_145:solo existe en LocalStack para guardar el zip local
  #checkov:skip=CKV2_AWS_6:solo existe en LocalStack para guardar el zip local
  #checkov:skip=CKV2_AWS_61:solo existe en LocalStack para guardar el zip local
  #checkov:skip=CKV2_AWS_62:solo existe en LocalStack para guardar el zip local
  bucket        = "${local.proyecto}-artefactos"
  force_destroy = true

  tags = {
    Name = "${local.proyecto}-artefactos"
  }
}

resource "aws_s3_object" "redimensionar_foto" {
  bucket = aws_s3_bucket.artefactos.id
  key    = "funciones/redimensionar-foto/${filemd5("${var.carpeta_funciones}/redimensionar-foto.zip")}.zip"
  source = "${var.carpeta_funciones}/redimensionar-foto.zip"
}
