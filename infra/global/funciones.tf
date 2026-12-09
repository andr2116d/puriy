locals {
  arn_lambda = "arn:aws:lambda:${var.region}:${var.cuenta_id}"
  arn_sqs    = "arn:aws:sqs:${var.region}:${var.cuenta_id}"
}

data "aws_iam_policy_document" "lectura_funciones" {
  statement {
    sid = "LeerFunciones"
    actions = [
      "lambda:GetFunction",
      "lambda:GetFunctionCodeSigningConfig",
      "lambda:GetFunctionRecursionConfig",
      "lambda:GetPolicy",
      "lambda:GetRuntimeManagementConfig",
      "lambda:ListTags",
      "lambda:ListVersionsByFunction",
    ]
    resources = ["${local.arn_lambda}:function:${local.proyecto}-*"]
  }

  statement {
    sid       = "LeerColasDeErrores"
    actions   = ["sqs:GetQueueAttributes", "sqs:ListQueueTags"]
    resources = ["${local.arn_sqs}:${local.proyecto}-*"]
  }
}

#trivy:ignore:AWS-0342 los roles solo se pasan a Lambda y con el prefijo del entorno
data "aws_iam_policy_document" "escritura_funciones" {
  for_each = local.ramas_por_entorno

  statement {
    sid = "FuncionesDelEntorno"
    actions = [
      "lambda:CreateFunction",
      "lambda:DeleteFunction",
      "lambda:PutFunctionRecursionConfig",
      "lambda:TagResource",
      "lambda:UntagResource",
      "lambda:UpdateFunctionCode",
      "lambda:UpdateFunctionConfiguration",
    ]
    resources = ["${local.arn_lambda}:function:${local.proyecto}-${each.key}-*"]
  }

  # Solo S3 puede recibir permiso para disparar una función, como el bucket de las fotos.
  statement {
    sid       = "DejarQueS3DispareLasFunciones"
    actions   = ["lambda:AddPermission", "lambda:RemovePermission"]
    resources = ["${local.arn_lambda}:function:${local.proyecto}-${each.key}-*"]

    condition {
      test     = "StringEquals"
      variable = "lambda:Principal"
      values   = ["s3.amazonaws.com"]
    }
  }

  statement {
    sid = "ColasDeErroresDelEntorno"
    actions = [
      "sqs:CreateQueue",
      "sqs:DeleteQueue",
      "sqs:SetQueueAttributes",
      "sqs:TagQueue",
      "sqs:UntagQueue",
    ]
    resources = ["${local.arn_sqs}:${local.proyecto}-${each.key}-*"]
  }

  statement {
    sid       = "PasarRolesALasFunciones"
    actions   = ["iam:PassRole"]
    resources = ["${local.arn_iam}:role/${local.proyecto}-${each.key}-*"]

    condition {
      test     = "StringEquals"
      variable = "iam:PassedToService"
      values   = ["lambda.amazonaws.com"]
    }
  }

  # Lambda cifra las variables de entorno con la llave de la función a nombre de quien la despliega.
  statement {
    sid       = "CifrarLasVariablesDeLasFunciones"
    actions   = ["kms:CreateGrant", "kms:Encrypt"]
    resources = ["${local.arn_kms}:key/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }
  }

  # Lambda baja el zip del bucket de artefactos con los permisos de quien despliega.
  statement {
    sid       = "LeerLosZips"
    actions   = ["s3:GetObject", "s3:GetObjectVersion"]
    resources = ["${aws_s3_bucket.artefactos.arn}/funciones/*"]
  }

  statement {
    sid       = "ListarLosZips"
    actions   = ["s3:ListBucket"]
    resources = [aws_s3_bucket.artefactos.arn]

    condition {
      test     = "StringLike"
      variable = "s3:prefix"
      values   = ["funciones/*"]
    }
  }

  statement {
    sid       = "DescifrarLosZips"
    actions   = ["kms:Decrypt"]
    resources = [aws_kms_key.artefactos.arn]
  }

  # Solo dev compila y sube los zips; qa y prod despliegan los que ya pasaron por dev.
  dynamic "statement" {
    for_each = each.key == "dev" ? [true] : []

    content {
      sid       = "SubirLosZips"
      actions   = ["s3:PutObject"]
      resources = ["${aws_s3_bucket.artefactos.arn}/funciones/*"]
    }
  }

  dynamic "statement" {
    for_each = each.key == "dev" ? [true] : []

    content {
      sid       = "CifrarLosZips"
      actions   = ["kms:GenerateDataKey"]
      resources = [aws_kms_key.artefactos.arn]
    }
  }
}

resource "aws_iam_policy" "lectura_funciones" {
  name        = "${local.proyecto}-github-leer-funciones"
  description = "Lectura de las funciones y sus colas de errores de todos los entornos, para el plan y para refrescar antes de desplegar."
  policy      = data.aws_iam_policy_document.lectura_funciones.json

  tags = {
    Name = "${local.proyecto}-github-leer-funciones"
  }
}

resource "aws_iam_policy" "escritura_funciones" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-funciones-${each.key}"
  description = "Crea, cambia y borra las funciones del entorno ${each.key} y sus colas de errores, con el zip del bucket de artefactos."
  policy      = data.aws_iam_policy_document.escritura_funciones[each.key].json

  tags = {
    Name = "${local.proyecto}-github-funciones-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "plan_lectura_funciones" {
  role       = aws_iam_role.plan.name
  policy_arn = aws_iam_policy.lectura_funciones.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_lectura_funciones" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.lectura_funciones.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_funciones" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_funciones[each.key].arn
}
