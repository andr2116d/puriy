locals {
  tareas_maximas = coalesce(var.tareas_maximas, var.tareas)
}

# El objetivo existe aunque no haya a dónde escalar: así el mínimo siempre es la cantidad de
# tareas del entorno, también cuando esta cambia después de crear el servicio.
resource "aws_appautoscaling_target" "this" {
  service_namespace  = "ecs"
  scalable_dimension = "ecs:service:DesiredCount"
  resource_id        = "service/${aws_ecs_cluster.this.name}/${aws_ecs_service.this.name}"
  min_capacity       = var.tareas
  max_capacity       = local.tareas_maximas

  tags = {
    Name = "${local.nombre}-api"
  }
}

# Suma tareas rápido cuando llega la gente y las quita despacio, para no quedarse corto si el
# pico vuelve a los pocos minutos.
resource "aws_appautoscaling_policy" "cpu" {
  count = local.tareas_maximas > var.tareas ? 1 : 0

  name               = "${local.nombre}-api-cpu"
  policy_type        = "TargetTrackingScaling"
  service_namespace  = aws_appautoscaling_target.this.service_namespace
  scalable_dimension = aws_appautoscaling_target.this.scalable_dimension
  resource_id        = aws_appautoscaling_target.this.resource_id

  target_tracking_scaling_policy_configuration {
    target_value       = 60
    scale_out_cooldown = 60
    scale_in_cooldown  = 300

    predefined_metric_specification {
      predefined_metric_type = "ECSServiceAverageCPUUtilization"
    }
  }
}
