output "url_avisos" {
  description = "Dirección donde la pasarela manda sus avisos, con POST."
  value       = "${aws_api_gateway_stage.this.invoke_url}/avisos"
}

output "cola_avisos_arn" {
  description = "Cola FIFO de avisos, que dispara la Lambda recibir-aviso-pago."
  value       = aws_sqs_queue.avisos.arn
}

output "cola_errores_arn" {
  description = "Cola de errores de los avisos, que vigila una alarma."
  value       = aws_sqs_queue.errores.arn
}

output "grupo_seguridad_id" {
  description = "Grupo de seguridad de las dos Lambdas, que va en su red y que el RDS Proxy deja entrar. Sin red, null."
  value       = one(aws_security_group.this[*].id)
}

output "horario_arn" {
  description = "Horario que concilia los pagos en revisión cada 5 minutos."
  value       = aws_scheduler_schedule.conciliar.arn
}
