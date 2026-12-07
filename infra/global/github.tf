locals {
  github = {
    prefijo_sub    = "repo:andr2116d@168318341/puriy@1487153264"
    repositorio_id = "1487153264"
    propietario_id = "168318341"
  }

  ramas_por_entorno = {
    dev  = "dev"
    qa   = "qa"
    prod = "main"
  }

  roles_github = merge(
    {
      plan = {
        subs = [for rama in values(local.ramas_por_entorno) : "${local.github.prefijo_sub}:ref:refs/heads/${rama}"]
        ref  = null
      }
    },
    {
      for entorno, rama in local.ramas_por_entorno : "despliegue-${entorno}" => {
        subs = ["${local.github.prefijo_sub}:environment:${entorno}"]
        ref  = "refs/heads/${rama}"
      }
    },
  )

  arn_estados = "${aws_s3_bucket.estado.arn}/entornos"
}

# El proveedor de GitHub es uno solo por cuenta, por eso se lee y no se crea.
data "aws_iam_openid_connect_provider" "github" {
  url = "https://token.actions.githubusercontent.com"
}

data "aws_iam_policy_document" "confianza_github" {
  for_each = local.roles_github

  statement {
    actions = ["sts:AssumeRoleWithWebIdentity"]

    principals {
      type        = "Federated"
      identifiers = [data.aws_iam_openid_connect_provider.github.arn]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:aud"
      values   = ["sts.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:sub"
      values   = each.value.subs
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:repository_id"
      values   = [local.github.repositorio_id]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:repository_owner_id"
      values   = [local.github.propietario_id]
    }

    dynamic "condition" {
      for_each = each.value.ref == null ? [] : [each.value.ref]

      content {
        test     = "StringEquals"
        variable = "token.actions.githubusercontent.com:ref"
        values   = [condition.value]
      }
    }
  }
}

data "aws_iam_policy_document" "permisos_plan" {
  statement {
    sid       = "ListarEstados"
    actions   = ["s3:ListBucket"]
    resources = [aws_s3_bucket.estado.arn]

    condition {
      test     = "StringLike"
      variable = "s3:prefix"
      values   = ["entornos/*"]
    }
  }

  statement {
    sid       = "LeerEstados"
    actions   = ["s3:GetObject"]
    resources = ["${local.arn_estados}/*"]
  }

  statement {
    sid       = "TomarElBloqueo"
    actions   = ["s3:PutObject", "s3:DeleteObject"]
    resources = ["${local.arn_estados}/*.tflock"]
  }

  statement {
    sid       = "UsarLaLlaveDelEstado"
    actions   = ["kms:Decrypt", "kms:Encrypt", "kms:GenerateDataKey"]
    resources = [aws_kms_key.estado.arn]
  }
}

resource "aws_iam_role" "plan" {
  #checkov:skip=CKV_AWS_393:Checkov no reconoce el formato inmutable del sub de GitHub (dueño@id/repo@id), y el rol además exige el repo y su dueño por ID
  name                 = "${local.proyecto}-github-plan"
  description          = "Lo asume GitHub Actions para el plan de Terraform; solo lee el estado."
  assume_role_policy   = data.aws_iam_policy_document.confianza_github["plan"].json
  max_session_duration = 3600

  tags = {
    Name = "${local.proyecto}-github-plan"
  }
}

resource "aws_iam_role_policy" "plan" {
  name   = "leer-estado"
  role   = aws_iam_role.plan.id
  policy = data.aws_iam_policy_document.permisos_plan.json
}

data "aws_iam_policy_document" "permisos_despliegue" {
  for_each = local.ramas_por_entorno

  statement {
    sid       = "ListarSuEstado"
    actions   = ["s3:ListBucket"]
    resources = [aws_s3_bucket.estado.arn]

    condition {
      test     = "StringLike"
      variable = "s3:prefix"
      values   = ["entornos/${each.key}/*"]
    }
  }

  statement {
    sid       = "LeerYEscribirSuEstado"
    actions   = ["s3:GetObject", "s3:PutObject"]
    resources = ["${local.arn_estados}/${each.key}/terraform.tfstate"]
  }

  statement {
    sid       = "TomarSuBloqueo"
    actions   = ["s3:GetObject", "s3:PutObject", "s3:DeleteObject"]
    resources = ["${local.arn_estados}/${each.key}/terraform.tfstate.tflock"]
  }

  statement {
    sid       = "UsarLaLlaveDelEstado"
    actions   = ["kms:Decrypt", "kms:Encrypt", "kms:GenerateDataKey"]
    resources = [aws_kms_key.estado.arn]
  }
}

resource "aws_iam_role" "despliegue" {
  #checkov:skip=CKV_AWS_393:Checkov no reconoce el formato inmutable del sub de GitHub (dueño@id/repo@id), y el rol además exige el repo y su dueño por ID
  for_each = local.ramas_por_entorno

  name                 = "${local.proyecto}-github-despliegue-${each.key}"
  description          = "Lo asume GitHub Actions para desplegar el entorno ${each.key} desde la rama ${each.value}."
  assume_role_policy   = data.aws_iam_policy_document.confianza_github["despliegue-${each.key}"].json
  max_session_duration = 3600

  tags = {
    Name = "${local.proyecto}-github-despliegue-${each.key}"
  }
}

resource "aws_iam_role_policy" "despliegue" {
  for_each = local.ramas_por_entorno

  name   = "estado-${each.key}"
  role   = aws_iam_role.despliegue[each.key].id
  policy = data.aws_iam_policy_document.permisos_despliegue[each.key].json
}
