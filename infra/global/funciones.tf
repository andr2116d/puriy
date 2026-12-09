locals {
  arn_lambda = "arn:aws:lambda:${var.region}:${var.cuenta_id}"
  arn_sqs    = "arn:aws:sqs:${var.region}:${var.cuenta_id}"
}

data "aws_iam_policy_document" "lectura_funciones" {
  statement {
    sid = "LeerLasFunciones"
    actions = [
      "lambda:GetFunction",
      "lambda:GetFunctionCodeSigningConfig",
      "lambda:GetFunctionConcurrency",
      "lambda:GetFunctionConfiguration",
      "lambda:GetPolicy",
      "lambda:ListTags",
      "lambda:ListVersionsByFunction",
    ]
    resources = ["${local.arn_lambda}:function:${local.proyecto}-*"]
  }

  statement {
    sid       = "LeerLasColas"
    actions   = ["sqs:GetQueueAttributes", "sqs:ListQueueTags"]
    resources = ["${local.arn_sqs}:${local.proyecto}-*"]
  }
}

#trivy:ignore:AWS-0342 solo se pasan los roles del entorno, y solo a Lambda
data "aws_iam_policy_document" "escritura_funciones" {
  for_each = local.ramas_por_entorno

  statement {
    sid = "FuncionesDelEntorno"
    actions = [
      "lambda:AddPermission",
      "lambda:CreateFunction",
      "lambda:DeleteFunction",
      "lambda:DeleteFunctionConcurrency",
      "lambda:PutFunctionConcurrency",
      "lambda:RemovePermission",
      "lambda:TagResource",
      "lambda:UntagResource",
      "lambda:UpdateFunctionCode",
      "lambda:UpdateFunctionConfiguration",
    ]
    resources = ["${local.arn_lambda}:function:${local.proyecto}-${each.key}-*"]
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

  statement {
    sid       = "ColasDelEntorno"
    actions   = ["sqs:CreateQueue", "sqs:DeleteQueue", "sqs:SetQueueAttributes", "sqs:TagQueue", "sqs:UntagQueue"]
    resources = ["${local.arn_sqs}:${local.proyecto}-${each.key}-*"]
  }

  # Lambda lee el zip con los permisos de quien crea o actualiza la función.
  statement {
    sid       = "LeerLosZipDeLasFunciones"
    actions   = ["s3:GetObject"]
    resources = ["${aws_s3_bucket.artefactos.arn}/lambdas/*"]
  }

  statement {
    sid       = "DescifrarLosZip"
    actions   = each.key == "dev" ? ["kms:Decrypt", "kms:GenerateDataKey"] : ["kms:Decrypt"]
    resources = [aws_kms_key.artefactos.arn]

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["s3.${var.region}.amazonaws.com"]
    }
  }

  # Solo dev construye y sube los zip; qa y prod despliegan los que ya pasaron por dev.
  dynamic "statement" {
    for_each = each.key == "dev" ? [true] : []

    content {
      sid       = "SubirLosZipDeLasFunciones"
      actions   = ["s3:PutObject"]
      resources = ["${aws_s3_bucket.artefactos.arn}/lambdas/*"]
    }
  }

  dynamic "statement" {
    for_each = each.key == "dev" ? [true] : []

    content {
      sid       = "RevisarLosZipDeLasFunciones"
      actions   = ["s3:ListBucket"]
      resources = [aws_s3_bucket.artefactos.arn]
    }
  }
}

resource "aws_iam_policy" "lectura_funciones" {
  name        = "${local.proyecto}-github-leer-funciones"
  description = "Lectura de las Lambdas y sus colas de todos los entornos, para el plan y para refrescar antes de desplegar."
  policy      = data.aws_iam_policy_document.lectura_funciones.json

  tags = {
    Name = "${local.proyecto}-github-leer-funciones"
  }
}

resource "aws_iam_policy" "escritura_funciones" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-funciones-${each.key}"
  description = "Crea, cambia y borra las Lambdas y sus colas del entorno ${each.key}."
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
