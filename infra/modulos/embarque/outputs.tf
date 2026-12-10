output "grupo_horarios_name" {
  description = "Grupo de EventBridge Scheduler donde se crea el horario de cada salida."
  value       = aws_scheduler_schedule_group.this.name
}

output "cola_errores_arn" {
  description = "Cola donde quedan los avisos de cierre que EventBridge Scheduler no pudo entregar, para pasarla como destino de fallos al crear el horario de cada salida."
  value       = aws_sqs_queue.errores.arn
}