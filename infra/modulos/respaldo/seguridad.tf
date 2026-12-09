locals {
  regiones_instantaneas = compact([data.aws_region.this.region, var.region_copia])
  instantaneas          = [for region in local.regiones_instantaneas : "arn:aws:rds:${region}:${data.aws_caller_identity.this.account_id}:snapshot:awsbackup:*"]
  bovedas               = concat([aws_backup_vault.this.arn], aws_backup_vault.copia[*].arn)
  bases                 = "arn:aws:rds:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:db:*"
  llaves_del_entorno    = [for region in local.regiones_instantaneas : "arn:aws:kms:${region}:${data.aws_caller_identity.this.account_id}:key/*"]
}

data "aws_iam_policy_document" "confianza" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["backup.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }
  }
}

# Lo mismo que la política administrada de AWS Backup necesita para RDS, pero solo sobre las bases
# con la etiqueta del entorno, las instantáneas que crea AWS Backup (awsbackup:*) y sus propias
# bóvedas.
data "aws_iam_policy_document" "permisos" {
  statement {
    sid       = "LeerYCopiarLaBaseDelEntorno"
    actions   = ["rds:AddTagsToResource", "rds:CreateDBSnapshot", "rds:DescribeDBInstances", "rds:DescribeDBSnapshots", "rds:ListTagsForResource"]
    resources = [local.bases]

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [var.entorno]
    }
  }

  # La instantánea todavía no existe cuando se crea, así que no tiene etiqueta que revisar.
  statement {
    sid       = "CrearSusInstantaneas"
    actions   = ["rds:AddTagsToResource", "rds:CreateDBSnapshot"]
    resources = local.instantaneas
  }

  statement {
    sid       = "CopiarYLeerSusInstantaneas"
    actions   = ["rds:AddTagsToResource", "rds:CopyDBSnapshot", "rds:DescribeDBSnapshots", "rds:ListTagsForResource"]
    resources = local.instantaneas
  }

  statement {
    sid       = "BorrarSusInstantaneas"
    actions   = ["rds:DeleteDBSnapshot", "rds:ModifyDBSnapshotAttribute"]
    resources = local.instantaneas
  }

  statement {
    sid       = "GuardarEnSusBovedas"
    actions   = ["backup:CopyFromBackupVault", "backup:CopyIntoBackupVault", "backup:DescribeBackupVault"]
    resources = local.bovedas
  }

  statement {
    sid       = "EtiquetarSusCopias"
    actions   = ["backup:TagResource"]
    resources = ["arn:aws:backup:*:${data.aws_caller_identity.this.account_id}:recovery-point:*"]

    condition {
      test     = "StringEquals"
      variable = "aws:PrincipalAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }
  }

  statement {
    sid       = "LeerLasLlaves"
    actions   = ["kms:DescribeKey"]
    resources = local.llaves_del_entorno

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [var.entorno]
    }
  }

  # Al copiar a otra región, AWS Backup consulta su llave administrada aunque la bóveda use una
  # propia. Esa llave es de AWS y no lleva etiquetas, así que se reconoce por su alias.
  statement {
    sid       = "LeerLaLlaveDeAwsBackup"
    actions   = ["kms:DescribeKey"]
    resources = local.llaves_del_entorno

    condition {
      test     = "ForAnyValue:StringEquals"
      variable = "kms:ResourceAliases"
      values   = ["alias/aws/backup"]
    }
  }

  # RDS cifra cada instantánea y su copia en otra región con permisos que AWS Backup le da sobre la
  # llave de la base o de la bóveda; solo puede darlos a un servicio de AWS, nunca a una persona.
  statement {
    sid       = "DarPermisoALasInstantaneas"
    actions   = ["kms:CreateGrant"]
    resources = local.llaves_del_entorno

    condition {
      test     = "Bool"
      variable = "kms:GrantIsForAWSResource"
      values   = ["true"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:ResourceTag/Entorno"
      values   = [var.entorno]
    }
  }
}

resource "aws_iam_role" "this" {
  name               = "${local.nombre}-respaldo"
  description        = "Lo asume AWS Backup para copiar la base de ${local.nombre}."
  assume_role_policy = data.aws_iam_policy_document.confianza.json

  tags = {
    Name    = "${local.nombre}-respaldo"
    Entorno = var.entorno
  }
}

resource "aws_iam_role_policy" "this" {
  name   = "copiar-la-base"
  role   = aws_iam_role.this.id
  policy = data.aws_iam_policy_document.permisos.json
}
