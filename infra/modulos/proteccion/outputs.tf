output "web_acl_arn" {
  description = "ARN del WAF, que la distribución de CloudFront recibe en su web_acl_id."
  value       = aws_wafv2_web_acl.this.arn
}

output "log_group_name" {
  description = "Grupo de logs con los pedidos que revisa el WAF."
  value       = aws_cloudwatch_log_group.this.name
}

# AWS deja vacía la dirección del SDK hasta que el WAF tiene la regla de desafío. Así pasa al
# agregarla a un WAF que ya existía: ese despliegue la agrega y el siguiente le da el SDK a la web.
output "desafio" {
  description = "Dirección del SDK de WAF con que la web resuelve el desafío sin recargar la página, porque los pedidos a la API no pueden mostrarlo, y su origen sin la ruta, que la CSP permite. Mientras AWS no da la dirección, null."
  value = aws_wafv2_web_acl.this.application_integration_url == "" ? null : {
    url    = aws_wafv2_web_acl.this.application_integration_url
    origen = regex("^https://[^/]+", aws_wafv2_web_acl.this.application_integration_url)
  }
}

output "web_acl_regional_arn" {
  description = "ARN del WAF regional, que se asocia al stage de cada API de la región."
  value       = aws_wafv2_web_acl.regional.arn
}
