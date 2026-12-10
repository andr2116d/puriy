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