locals {
  arn_rds     = "arn:aws:rds:${var.region}:${var.cuenta_id}"
  arn_secreto = "arn:aws:secretsmanager:${var.region}:${var.cuenta_id}:secret"
}

data "aws_iam_policy_document" "lectura_base_datos" {
  statement {
    sid = "LeerLaBase"
    actions = [
      "rds:DescribeDBInstances",
      "rds:DescribeDBParameterGroups",
      "rds:DescribeDBParameters",
      "rds:DescribeDBSnapshots",
      "rds:DescribeDBSubnetGroups",
      "rds:ListTagsForResource",
    ]
    resources = ["${local.arn_rds}:*"]
  }
}

#trivy:ignore:AWS-0342 solo se pasa el rol de monitoreo del entorno, y solo a RDS
data "aws_iam_policy_document" "escritura_base_datos" {
  for_each = local.ramas_por_entorno

  # Crear la base también se autoriza sobre su grupo de subredes, sus parámetros y el grupo de
  # opciones por defecto de PostgreSQL, que AWS le asigna sola; al borrarla se crea el snapshot final.
  statement {
    sid = "BaseDelEntorno"
    actions = [
      "rds:AddTagsToResource",
      "rds:CreateDBInstance",
      "rds:CreateDBParameterGroup",
      "rds:CreateDBSnapshot",
      "rds:CreateDBSubnetGroup",
      "rds:DeleteDBInstance",
      "rds:DeleteDBParameterGroup",
      "rds:DeleteDBSubnetGroup",
      "rds:ModifyDBInstance",
      "rds:ModifyDBParameterGroup",
      "rds:ModifyDBSubnetGroup",
      "rds:RemoveTagsFromResource",
    ]
    resources = [
      "${local.arn_rds}:db:${local.proyecto}-${each.key}",
      "${local.arn_rds}:subgrp:${local.proyecto}-${each.key}-*",
      "${local.arn_rds}:pg:${local.proyecto}-${each.key}-*",
      "${local.arn_rds}:snapshot:${local.proyecto}-${each.key}-*",
      "${local.arn_rds}:og:default:postgres-*",
    ]
  }

  # RDS usa la llave del entorno para cifrar el disco, Performance Insights y el secreto del
  # administrador; el pipeline solo la presta a esos servicios, nunca la usa directo.
  statement {
    sid       = "UsarLaLlaveDesdeRds"
    actions   = ["kms:CreateGrant", "kms:Decrypt", "kms:DescribeKey", "kms:GenerateDataKey"]
    resources = ["${local.arn_kms}:key/*"]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [each.key]
    }

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["rds.${var.region}.amazonaws.com", "secretsmanager.${var.region}.amazonaws.com"]
    }
  }

  # RDS crea el secreto del administrador con un nombre propio que empieza con rds!, y lo hace en
  # nombre de quien crea la base.
  statement {
    sid       = "SecretoQueCreaRds"
    actions   = ["secretsmanager:CreateSecret", "secretsmanager:DeleteSecret", "secretsmanager:RotateSecret", "secretsmanager:TagResource"]
    resources = ["${local.arn_secreto}:rds!*"]

    condition {
      test     = "ForAnyValue:StringEquals"
      variable = "aws:CalledVia"
      values   = ["rds.amazonaws.com"]
    }
  }

  statement {
    sid = "LogsDeLaBase"
    actions = [
      "logs:AssociateKmsKey",
      "logs:CreateLogGroup",
      "logs:DeleteLogGroup",
      "logs:DeleteRetentionPolicy",
      "logs:DisassociateKmsKey",
      "logs:PutRetentionPolicy",
      "logs:TagResource",
      "logs:UntagResource",
    ]
    resources = ["${local.arn_logs}:log-group:/aws/rds/instance/${local.proyecto}-${each.key}/*"]
  }

  # El rol lo asume el monitoreo de RDS, pero quien lo recibe al crear la base es RDS, y eso es lo
  # que AWS revisa en el momento de pasarlo.
  statement {
    sid       = "PasarElRolDeMonitoreo"
    actions   = ["iam:PassRole"]
    resources = ["${local.arn_iam}:role/${local.proyecto}-${each.key}-base-datos-monitoreo"]

    condition {
      test     = "StringEquals"
      variable = "iam:PassedToService"
      values   = ["rds.amazonaws.com"]
    }
  }
}

resource "aws_iam_policy" "lectura_base_datos" {
  name        = "${local.proyecto}-github-leer-base-datos"
  description = "Lectura de las bases de datos de todos los entornos, para el plan y para refrescar antes de desplegar."
  policy      = data.aws_iam_policy_document.lectura_base_datos.json

  tags = {
    Name = "${local.proyecto}-github-leer-base-datos"
  }
}

resource "aws_iam_policy" "escritura_base_datos" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-base-datos-${each.key}"
  description = "Crea, cambia y borra la base de datos del entorno ${each.key}, con su secreto, sus logs y su rol de monitoreo."
  policy      = data.aws_iam_policy_document.escritura_base_datos[each.key].json

  tags = {
    Name = "${local.proyecto}-github-base-datos-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "plan_lectura_base_datos" {
  role       = aws_iam_role.plan.name
  policy_arn = aws_iam_policy.lectura_base_datos.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_lectura_base_datos" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.lectura_base_datos.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_base_datos" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_base_datos[each.key].arn
}
