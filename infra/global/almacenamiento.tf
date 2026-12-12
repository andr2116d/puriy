# Los buckets y los secretos de cualquier capacidad, como la web, las fotos, los documentos, las
# reclamaciones o la llave de la pasarela, se limitan por el nombre del entorno.
data "aws_iam_policy_document" "lectura_almacenamiento" {
  statement {
    sid = "LeerLosBuckets"
    actions = [
      "s3:GetAccelerateConfiguration",
      "s3:GetBucketAcl",
      "s3:GetBucketCORS",
      "s3:GetBucketLocation",
      "s3:GetBucketLogging",
      "s3:GetBucketNotification",
      "s3:GetBucketObjectLockConfiguration",
      "s3:GetBucketOwnershipControls",
      "s3:GetBucketPolicy",
      "s3:GetBucketPublicAccessBlock",
      "s3:GetBucketRequestPayment",
      "s3:GetBucketTagging",
      "s3:GetBucketVersioning",
      "s3:GetBucketWebsite",
      "s3:GetEncryptionConfiguration",
      "s3:GetLifecycleConfiguration",
      "s3:GetReplicationConfiguration",
      "s3:ListBucket",
      "s3:ListBucketVersions",
    ]
    resources = ["arn:aws:s3:::${local.proyecto}-*"]
  }

  # El valor de un secreto nunca se lee desde el pipeline: lo pone una persona o se escribe con un
  # argumento de solo escritura.
  statement {
    sid = "LeerLosSecretos"
    actions = [
      "secretsmanager:DescribeSecret",
      "secretsmanager:GetResourcePolicy",
      "secretsmanager:ListSecretVersionIds",
    ]
    resources = ["${local.arn_secreto}:${local.proyecto}-*"]
  }
}

data "aws_iam_policy_document" "escritura_almacenamiento" {
  for_each = local.ramas_por_entorno

  # Dev y qa se destruyen y vuelven a crear, y un bucket con versiones solo se borra vacío. Prod no
  # lo necesita y guarda los comprobantes, así que su despliegue no puede vaciar nada.
  dynamic "statement" {
    for_each = each.key == "prod" ? [] : [true]

    content {
      sid       = "VaciarLosBucketsDelEntornoAlDestruirlo"
      actions   = ["s3:DeleteObject", "s3:DeleteObjectVersion"]
      resources = ["arn:aws:s3:::${local.proyecto}-${each.key}-*/*"]
    }
  }

  statement {
    sid = "BucketsDelEntorno"
    actions = [
      "s3:CreateBucket",
      "s3:DeleteBucket",
      "s3:DeleteBucketPolicy",
      "s3:PutBucketCORS",
      "s3:PutBucketNotification",
      "s3:PutBucketObjectLockConfiguration",
      "s3:PutBucketOwnershipControls",
      "s3:PutBucketPolicy",
      "s3:PutBucketPublicAccessBlock",
      "s3:PutBucketTagging",
      "s3:PutBucketVersioning",
      "s3:PutEncryptionConfiguration",
      "s3:PutLifecycleConfiguration",
    ]
    resources = ["arn:aws:s3:::${local.proyecto}-${each.key}-*"]
  }

  statement {
    sid       = "CrearSecretosConSuEtiqueta"
    actions   = ["secretsmanager:CreateSecret", "secretsmanager:TagResource"]
    resources = ["${local.arn_secreto}:${local.proyecto}-${each.key}-*"]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }

  statement {
    sid = "SecretosDelEntorno"
    actions = [
      "secretsmanager:DeleteResourcePolicy",
      "secretsmanager:DeleteSecret",
      "secretsmanager:PutResourcePolicy",
      "secretsmanager:PutSecretValue",
      "secretsmanager:RestoreSecret",
      "secretsmanager:UntagResource",
      "secretsmanager:UpdateSecret",
      "secretsmanager:ValidateResourcePolicy",
    ]
    resources = ["${local.arn_secreto}:${local.proyecto}-${each.key}-*"]
  }

  # Un secreto cifrado con una llave propia necesita la llave al crearse y al recibir un valor.
  statement {
    sid       = "CifrarSecretosDelEntorno"
    actions   = ["kms:Decrypt", "kms:GenerateDataKey"]
    resources = ["${local.arn_kms}:key/*"]

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["secretsmanager.${var.region}.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }
}

resource "aws_iam_policy" "escritura_almacenamiento" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-almacenamiento-${each.key}"
  description = "Crea, cambia y borra los buckets y los secretos del entorno ${each.key}, solo con su nombre."
  policy      = data.aws_iam_policy_document.escritura_almacenamiento[each.key].json

  tags = {
    Name = "${local.proyecto}-github-almacenamiento-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_almacenamiento" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_almacenamiento[each.key].arn
}
