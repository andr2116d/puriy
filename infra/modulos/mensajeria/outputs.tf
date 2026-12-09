output "tema_arn" {
  description = "Tema de eventos, donde publica el trabajador del núcleo lo que guarda el outbox."
  value       = aws_sns_topic.this.arn
}

output "colas" {
  description = "Cada cola por consumidor, con su ARN para que su Lambda la lea y su URL."
  value       = { for nombre, cola in aws_sqs_queue.cola : nombre => { arn = cola.arn, url = cola.id } }
}

output "colas_errores_arn" {
  description = "Cola de errores de cada consumidor, para vigilarla con una alarma."
  value       = { for nombre, cola in aws_sqs_queue.errores : nombre => cola.arn }
}

output "llave_arn" {
  description = "Llave del tema. Quien publica necesita kms:GenerateDataKey y kms:Decrypt sobre ella, a través de SNS."
  value       = aws_kms_key.this.arn
}
