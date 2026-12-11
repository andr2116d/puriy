output "lambda_function_arn" {
  description = "ARN de la Lambda, para suscribirla a una cola o darle permiso de invocarla a otro servicio."
  value       = aws_lambda_function.this.arn
}

output "lambda_function_name" {
  description = "Nombre de la Lambda en AWS."
  value       = aws_lambda_function.this.function_name
}

output "rol_name" {
  description = "Rol de la Lambda, por si otro módulo le agrega un permiso."
  value       = aws_iam_role.this.name
}

output "cola_errores_arn" {
  description = "Cola donde quedan las invocaciones asíncronas que fallaron, para vigilarla con una alarma."
  value       = aws_sqs_queue.errores.arn
}

output "grupo_logs_name" {
  description = "Grupo de logs de la Lambda, donde un filtro puede contar lo que registra."
  value       = aws_cloudwatch_log_group.this.name
}

output "grupo_seguridad_id" {
  description = "Grupo de seguridad de la Lambda, que el RDS Proxy deja entrar. Sin red, null."
  value       = one(aws_security_group.this[*].id)
}
