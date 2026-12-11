output "web_acl_arn" {
  description = "ARN del WAF, que la distribución de CloudFront recibe en su web_acl_id."
  value       = aws_wafv2_web_acl.this.arn
}

output "log_group_name" {
  description = "Grupo de logs con los pedidos que revisa el WAF."
  value       = aws_cloudwatch_log_group.this.name
}

output "integracion_url" {
  description = "Dirección del SDK de WAF con que la web resuelve el desafío sin recargar la página, porque los pedidos a la API no pueden mostrarlo."
  value       = aws_wafv2_web_acl.this.application_integration_url
}

output "integracion_origen" {
  description = "Origen del SDK de WAF, sin la ruta, que la CSP de la web permite para cargar el script y pedir el token."
  value       = regex("^https://[^/]+", aws_wafv2_web_acl.this.application_integration_url)
}

output "web_acl_regional_arn" {
  description = "ARN del WAF regional, que se asocia al stage de cada API de la región."
  value       = aws_wafv2_web_acl.regional.arn
}
