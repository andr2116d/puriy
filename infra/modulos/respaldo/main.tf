# Este módulo se usa desde global, cuyo provider etiqueta todo con Entorno = global. Cada recurso
# lleva la etiqueta del entorno que respalda, porque su rol solo usa llaves de ese entorno.
locals {
  nombre = "${var.proyecto}-${var.entorno}"
  # Las copias corren de madrugada en Lima (UTC-5), cuando casi nadie compra.
  hora_diaria  = "cron(0 8 * * ? *)"
  hora_semanal = "cron(0 9 ? * SUN *)"

  reglas = merge(
    { diaria = { horario = local.hora_diaria, retencion = var.retencion_diaria_dias } },
    var.retencion_semanal_dias > 0 ? { semanal = { horario = local.hora_semanal, retencion = var.retencion_semanal_dias } } : {},
  )
}

data "aws_caller_identity" "this" {}

data "aws_region" "this" {}

data "aws_iam_policy_document" "llave" {
  #checkov:skip=CKV_AWS_109:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_111:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_356:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso

  statement {
    sid       = "CuentaAdministraLaLlave"
    actions   = ["kms:*"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${data.aws_caller_identity.this.account_id}:root"]
    }
  }
}

resource "aws_kms_key" "this" {
  description             = "Cifra la bóveda de respaldos de ${local.nombre}."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave.json

  tags = {
    Name    = "${local.nombre}-respaldo"
    Entorno = var.entorno
  }
}

resource "aws_kms_alias" "this" {
  name          = "alias/${local.nombre}-respaldo"
  target_key_id = aws_kms_key.this.key_id
}

resource "aws_backup_vault" "this" {
  name          = "${local.nombre}-respaldo"
  kms_key_arn   = aws_kms_key.this.arn
  force_destroy = !var.proteccion_borrado_habilitada

  tags = {
    Name    = "${local.nombre}-respaldo"
    Entorno = var.entorno
  }
}

resource "aws_kms_key" "copia" {
  count = var.region_copia == null ? 0 : 1

  region                  = var.region_copia
  description             = "Cifra la copia en ${coalesce(var.region_copia, "otra región")} de los respaldos de ${local.nombre}."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave.json

  tags = {
    Name    = "${local.nombre}-respaldo-copia"
    Entorno = var.entorno
  }
}

resource "aws_kms_alias" "copia" {
  count = var.region_copia == null ? 0 : 1

  region        = var.region_copia
  name          = "alias/${local.nombre}-respaldo-copia"
  target_key_id = aws_kms_key.copia[0].key_id
}

resource "aws_backup_vault" "copia" {
  count = var.region_copia == null ? 0 : 1

  region        = var.region_copia
  name          = "${local.nombre}-respaldo-copia"
  kms_key_arn   = aws_kms_key.copia[0].arn
  force_destroy = !var.proteccion_borrado_habilitada

  tags = {
    Name    = "${local.nombre}-respaldo-copia"
    Entorno = var.entorno
  }
}

resource "aws_backup_plan" "this" {
  name = "${local.nombre}-respaldo"

  dynamic "rule" {
    for_each = local.reglas

    content {
      rule_name         = rule.key
      target_vault_name = aws_backup_vault.this.name
      schedule          = rule.value.horario
      start_window      = 60
      completion_window = 240

      lifecycle {
        delete_after = rule.value.retencion
      }

      dynamic "copy_action" {
        for_each = var.region_copia == null ? [] : [true]

        content {
          destination_vault_arn = aws_backup_vault.copia[0].arn

          lifecycle {
            delete_after = rule.value.retencion
          }
        }
      }
    }
  }

  tags = {
    Name    = "${local.nombre}-respaldo"
    Entorno = var.entorno
  }
}

# La base se elige por su etiqueta Entorno, así este plan vive en global, lejos del pipeline, y
# empieza a copiar la base del entorno apenas existe.
resource "aws_backup_selection" "this" {
  name         = "${local.nombre}-base-datos"
  plan_id      = aws_backup_plan.this.id
  iam_role_arn = aws_iam_role.this.arn
  resources    = ["arn:aws:rds:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:db:*"]

  condition {
    string_equals {
      key   = "aws:ResourceTag/Entorno"
      value = var.entorno
    }
  }
}
