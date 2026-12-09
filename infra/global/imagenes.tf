data "aws_iam_policy_document" "llave_imagenes" {
  #checkov:skip=CKV_AWS_109:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_111:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_356:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso

  # ECR usa la llave con un permiso propio que crea junto con el repositorio, así que quienes suben o
  # bajan imágenes no necesitan permisos sobre ella.
  statement {
    sid       = "CuentaAdministraLaLlave"
    actions   = ["kms:*"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${var.cuenta_id}:root"]
    }
  }
}

resource "aws_kms_key" "imagenes" {
  description             = "Cifra las imágenes de los contenedores de Puriy."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave_imagenes.json

  tags = {
    Name = "${local.proyecto}-imagenes"
  }
}

resource "aws_kms_alias" "imagenes" {
  name          = "alias/${local.proyecto}-imagenes"
  target_key_id = aws_kms_key.imagenes.key_id
}

# Un solo repositorio para los tres entornos: la imagen se construye una vez en dev y qa y prod
# despliegan exactamente la misma.
resource "aws_ecr_repository" "api" {
  name                 = "${local.proyecto}-api"
  image_tag_mutability = "IMMUTABLE"
  force_delete         = false

  image_scanning_configuration {
    scan_on_push = true
  }

  encryption_configuration {
    encryption_type = "KMS"
    kms_key         = aws_kms_key.imagenes.arn
  }

  tags = {
    Name = "${local.proyecto}-api"
  }
}

resource "aws_ecr_lifecycle_policy" "api" {
  repository = aws_ecr_repository.api.name
  policy = jsonencode({
    rules = [
      {
        rulePriority = 1
        description  = "Borrar a los 7 días las capas que quedaron sin etiqueta."
        selection = {
          tagStatus   = "untagged"
          countType   = "sinceImagePushed"
          countUnit   = "days"
          countNumber = 7
        }
        action = { type = "expire" }
      },
      {
        rulePriority = 2
        description  = "Guardar las 100 imágenes más nuevas, de sobra para tener la de cada entorno."
        selection = {
          tagStatus   = "any"
          countType   = "imageCountMoreThan"
          countNumber = 100
        }
        action = { type = "expire" }
      },
    ]
  })
}
