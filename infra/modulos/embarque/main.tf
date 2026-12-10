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