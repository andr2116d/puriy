output "dominio_http" {
  description = "Dirección de AppSync Events donde publica la Lambda y que el navegador nombra al suscribirse."
  value       = aws_appsync_api.this.dns["HTTP"]
}

output "dominio_tiempo_real" {
  description = "Dirección a la que el navegador abre el WebSocket."
  value       = aws_appsync_api.this.dns["REALTIME"]
}

output "api_arn" {
  description = "ARN de la API de AppSync Events."
  value       = aws_appsync_api.this.api_arn
}

output "permisos_publicar_json" {
  description = "Política de la Lambda publicar-asientos: leer su cola y publicar en los canales de las salidas."
  value       = data.aws_iam_policy_document.publicar.json
}
