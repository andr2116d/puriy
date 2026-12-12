output "tema_alarmas_arn" {
  description = "Tema donde avisan las alarmas. Se le suscribe a mano un correo o un chat para recibirlas."
  value       = aws_sns_topic.this.arn
}

output "llave_arn" {
  description = "Llave del tema de alarmas, por si otro servicio necesita publicar en él."
  value       = aws_kms_key.this.arn
}

output "tablero_nombre" {
  description = "Tablero de CloudWatch con el estado de las alarmas y las métricas de la API, el trabajador y las Lambdas."
  value       = aws_cloudwatch_dashboard.this.dashboard_name
}

output "funciones_vigiladas" {
  description = "Clave corta de cada Lambda que tiene alarmas y gráficos, para que el entorno compruebe que ninguna quedó sin vigilar."
  value       = sort(keys(var.funciones))
}