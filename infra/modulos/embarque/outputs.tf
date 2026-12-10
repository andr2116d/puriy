output "grupo_horarios_name" {
  description = "Grupo de EventBridge Scheduler donde se crea el horario de cada salida."
  value       = aws_scheduler_schedule_group.this.name
}