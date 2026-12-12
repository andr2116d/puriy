resource "aws_scheduler_schedule_group" "this" {
  name = "${local.nombre}-pagos"

  tags = {
    Name = "${local.nombre}-pagos"
  }
}

# Solo EventBridge Scheduler asume el rol, en nombre de esta cuenta y para los horarios de su grupo.
data "aws_iam_policy_document" "confianza_horario" {
  statement {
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

resource "aws_iam_role" "horario" {
  name               = "${local.nombre}-pagos-horario"
  description        = "Rol con el que EventBridge Scheduler invoca la conciliación de los pagos en revisión."
  assume_role_policy = data.aws_iam_policy_document.confianza_horario.json

  tags = {
    Name = "${local.nombre}-pagos-horario"
  }
}

data "aws_iam_policy_document" "invocar_conciliacion" {
  statement {
    sid       = "InvocarLaConciliacion"
    actions   = ["lambda:InvokeFunction"]
    resources = [var.funcion_conciliar_arn]
  }
}

resource "aws_iam_role_policy" "horario" {
  name   = "invocar-la-conciliacion"
  role   = aws_iam_role.horario.id
  policy = data.aws_iam_policy_document.invocar_conciliacion.json
}

# Una corrida que falla no se repite: la siguiente llega a los 5 minutos y revisa lo mismo.
resource "aws_scheduler_schedule" "conciliar" {
  #checkov:skip=CKV_AWS_297:el horario no guarda datos: solo invoca la Lambda, sin cuerpo
  name                = "${local.nombre}-conciliar-pagos"
  group_name          = aws_scheduler_schedule_group.this.name
  description         = "Concilia cada 5 minutos los pagos que siguen en revisión."
  schedule_expression = "rate(5 minutes)"

  flexible_time_window {
    mode = "OFF"
  }

  target {
    arn      = var.funcion_conciliar_arn
    role_arn = aws_iam_role.horario.arn

    retry_policy {
      maximum_retry_attempts = 0
    }
  }
}
