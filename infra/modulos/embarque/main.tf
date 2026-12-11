locals {
  nombre = "${var.proyecto}-${var.entorno}"
}

# Cada salida tendrá aquí su horario. El pipeline solo puede administrar los grupos puriy-project-<entorno>-*.
resource "aws_scheduler_schedule_group" "this" {
  name = "${local.nombre}-embarque"

  tags = {
    Name = "${local.nombre}-embarque"
  }
}

# Si EventBridge Scheduler no logra invocar la función, el aviso espera aquí 14 días para revisarlo o
# volver a procesarlo.
resource "aws_sqs_queue" "errores" {
  name                      = "${local.nombre}-embarque-errores"
  message_retention_seconds = 1209600
  sqs_managed_sse_enabled   = true

  tags = {
    Name = "${local.nombre}-embarque-errores"
  }
}

data "aws_caller_identity" "this" {}

# Solo EventBridge Scheduler puede asumir el rol, en nombre de esta cuenta y para los horarios del grupo
# de embarque, así ni otra cuenta ni otro horario de esta pueden invocar la función con él.
data "aws_iam_policy_document" "confianza" {
  statement {
    sid     = "SoloSchedulerAsumeElRol"
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["scheduler.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }

    condition {
      test     = "ArnEquals"
      variable = "aws:SourceArn"
      values   = [aws_scheduler_schedule_group.this.arn]
    }
  }
}

resource "aws_iam_role" "horarios" {
  name               = "${local.nombre}-embarque-horarios"
  description        = "Rol con el que EventBridge Scheduler invoca la función que cierra el embarque de cada salida."
  assume_role_policy = data.aws_iam_policy_document.confianza.json

  tags = {
    Name = "${local.nombre}-embarque-horarios"
  }
}

# Los dos únicos permisos: invocar la función del manifiesto y dejar los fallos en la cola de errores.
data "aws_iam_policy_document" "permisos" {
  statement {
    sid       = "InvocarLaFuncionDelManifiesto"
    actions   = ["lambda:InvokeFunction"]
    resources = [var.funcion_arn]
  }

  statement {
    sid       = "DejarLosFallosEnLaCola"
    actions   = ["sqs:SendMessage"]
    resources = [aws_sqs_queue.errores.arn]
  }
}

resource "aws_iam_role_policy" "horarios" {
  name   = "invocar-y-registrar-fallos"
  role   = aws_iam_role.horarios.id
  policy = data.aws_iam_policy_document.permisos.json
}