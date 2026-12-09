output "lambda_function_arn" {
  description = "ARN de la función, el que reciben los servicios que la disparan."
  value       = aws_lambda_function.this.arn
}

output "lambda_function_name" {
  description = "Nombre de la función en Lambda."
  value       = aws_lambda_function.this.function_name
}

output "rol_name" {
  description = "Rol que asume la función."
  value       = aws_iam_role.this.name
}

output "cola_errores_arn" {
  description = "Cola donde quedan los eventos que fallaron en todos los reintentos."
  value       = aws_sqs_queue.errores.arn
}
