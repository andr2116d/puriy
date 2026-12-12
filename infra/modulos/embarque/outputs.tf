output "horario_name" {
  description = "Horario de EventBridge Scheduler que cierra los embarques vencidos cada 5 minutos."
  value       = aws_scheduler_schedule.cerrar.name
}

output "cola_errores_arn" {
  description = "Cola donde quedan los avisos de cierre que EventBridge Scheduler no pudo entregar a la función."
  value       = aws_sqs_queue.errores.arn
}
