locals {
  arn_cloudwatch  = "arn:aws:cloudwatch:${var.region}:${var.cuenta_id}"
  arn_tableros    = "arn:aws:cloudwatch::${var.cuenta_id}:dashboard"
  arn_xray        = "arn:aws:xray:${var.region}:${var.cuenta_id}"
  arn_scheduler   = "arn:aws:scheduler:${var.region}:${var.cuenta_id}"
  arn_autoescalar = "arn:aws:application-autoscaling:${var.region}:${var.cuenta_id}:scalable-target/*"
}

# Lo que hace falta para operar cada entorno: alarmas, tableros, trazas, horarios y el autoescalado
# de la API.
data "aws_iam_policy_document" "lectura_operacion" {
  #checkov:skip=CKV_AWS_356:listar los grupos y las reglas de X-Ray y describir el autoescalado no aceptan un recurso
  statement {
    sid       = "LeerAlarmas"
    actions   = ["cloudwatch:DescribeAlarms", "cloudwatch:ListTagsForResource"]
    resources = ["${local.arn_cloudwatch}:alarm:${local.proyecto}-*", "${local.arn_cloudwatch}:alarm:TargetTracking-service/${local.proyecto}-*"]
  }

  statement {
    sid       = "LeerTableros"
    actions   = ["cloudwatch:GetDashboard"]
    resources = ["${local.arn_tableros}/${local.proyecto}-*"]
  }

  statement {
    sid       = "LeerTrazas"
    actions   = ["xray:GetGroup", "xray:ListTagsForResource"]
    resources = ["${local.arn_xray}:group/${local.proyecto}-*/*", "${local.arn_xray}:sampling-rule/${local.proyecto}-*"]
  }

  statement {
    sid       = "LeerHorarios"
    actions   = ["scheduler:GetSchedule", "scheduler:GetScheduleGroup", "scheduler:ListTagsForResource"]
    resources = ["${local.arn_scheduler}:schedule-group/${local.proyecto}-*", "${local.arn_scheduler}:schedule/${local.proyecto}-*/*"]
  }

  statement {
    sid       = "LeerEtiquetasDelAutoescalado"
    actions   = ["application-autoscaling:ListTagsForResource"]
    resources = [local.arn_autoescalar]
  }

  statement {
    sid = "LeerLoDeLaOperacionQueNoSeLimitaPorRecurso"
    actions = [
      "application-autoscaling:DescribeScalableTargets",
      "application-autoscaling:DescribeScalingPolicies",
      "application-autoscaling:DescribeScheduledActions",
      "xray:GetGroups",
      "xray:GetSamplingRules",
    ]
    resources = ["*"]
  }
}

#trivy:ignore:AWS-0342 solo se pasan los roles del entorno, y solo a EventBridge Scheduler
data "aws_iam_policy_document" "escritura_operacion" {
  for_each = local.ramas_por_entorno

  statement {
    sid = "AlarmasDelEntorno"
    actions = [
      "cloudwatch:DeleteAlarms",
      "cloudwatch:PutCompositeAlarm",
      "cloudwatch:PutMetricAlarm",
      "cloudwatch:TagResource",
      "cloudwatch:UntagResource",
    ]
    resources = ["${local.arn_cloudwatch}:alarm:${local.proyecto}-${each.key}-*"]
  }

  # El autoescalado por objetivo crea y borra sus propias alarmas con las credenciales de quien pide
  # la política, y las nombra con el clúster y el servicio de ECS:
  # TargetTracking-service/<clúster>/<servicio>-AlarmHigh-<id>.
  statement {
    sid       = "AlarmasDelAutoescalado"
    actions   = ["cloudwatch:DeleteAlarms", "cloudwatch:DescribeAlarms", "cloudwatch:PutMetricAlarm"]
    resources = ["${local.arn_cloudwatch}:alarm:TargetTracking-service/${local.proyecto}-${each.key}/*"]
  }

  statement {
    sid       = "TablerosDelEntorno"
    actions   = ["cloudwatch:DeleteDashboards", "cloudwatch:PutDashboard"]
    resources = ["${local.arn_tableros}/${local.proyecto}-${each.key}-*"]
  }

  statement {
    sid = "TrazasDelEntorno"
    actions = [
      "xray:CreateGroup",
      "xray:CreateSamplingRule",
      "xray:DeleteGroup",
      "xray:DeleteSamplingRule",
      "xray:TagResource",
      "xray:UntagResource",
      "xray:UpdateGroup",
      "xray:UpdateSamplingRule",
    ]
    resources = ["${local.arn_xray}:group/${local.proyecto}-${each.key}-*/*", "${local.arn_xray}:sampling-rule/${local.proyecto}-${each.key}-*"]
  }

  statement {
    sid = "HorariosDelEntorno"
    actions = [
      "scheduler:CreateSchedule",
      "scheduler:CreateScheduleGroup",
      "scheduler:DeleteSchedule",
      "scheduler:DeleteScheduleGroup",
      "scheduler:TagResource",
      "scheduler:UntagResource",
      "scheduler:UpdateSchedule",
    ]
    resources = ["${local.arn_scheduler}:schedule-group/${local.proyecto}-${each.key}-*", "${local.arn_scheduler}:schedule/${local.proyecto}-${each.key}-*/*"]
  }

  statement {
    sid       = "PasarRolesALosHorarios"
    actions   = ["iam:PassRole"]
    resources = ["${local.arn_iam}:role/${local.proyecto}-${each.key}-*"]

    condition {
      test     = "StringEquals"
      variable = "iam:PassedToService"
      values   = ["scheduler.amazonaws.com"]
    }
  }

  # El ID de un objetivo de autoescalado lo inventa AWS y el servicio no acepta condiciones por
  # etiqueta, así que solo se puede limitar a los servicios de ECS de la cuenta. Igual, solo ajusta
  # cuántas tareas corren: cambiar el servicio sigue limitado al entorno en la escritura de la API.
  statement {
    sid = "AutoescalarServiciosDeEcs"
    actions = [
      "application-autoscaling:DeleteScalingPolicy",
      "application-autoscaling:DeleteScheduledAction",
      "application-autoscaling:DeregisterScalableTarget",
      "application-autoscaling:PutScalingPolicy",
      "application-autoscaling:PutScheduledAction",
      "application-autoscaling:RegisterScalableTarget",
    ]
    resources = [local.arn_autoescalar]

    condition {
      test     = "StringEquals"
      variable = "application-autoscaling:service-namespace"
      values   = ["ecs"]
    }
  }

  statement {
    sid       = "EtiquetarElAutoescaladoDelEntorno"
    actions   = ["application-autoscaling:TagResource"]
    resources = [local.arn_autoescalar]

    condition {
      test     = "StringEquals"
      variable = "aws:RequestTag/Entorno"
      values   = [each.key]
    }
  }
}

resource "aws_iam_policy" "escritura_operacion" {
  for_each = local.ramas_por_entorno

  name        = "${local.proyecto}-github-operacion-${each.key}"
  description = "Alarmas, tableros, trazas, horarios y autoescalado del entorno ${each.key}."
  policy      = data.aws_iam_policy_document.escritura_operacion[each.key].json

  tags = {
    Name = "${local.proyecto}-github-operacion-${each.key}"
  }
}

resource "aws_iam_role_policy_attachment" "despliegue_escritura_operacion" {
  for_each = local.ramas_por_entorno

  role       = aws_iam_role.despliegue[each.key].name
  policy_arn = aws_iam_policy.escritura_operacion[each.key].arn
}
