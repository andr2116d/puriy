output "web_acl_arn" {
  description = "ARN del WAF, que la distribución de CloudFront recibe en su web_acl_id."
  value       = aws_wafv2_web_acl.this.arn
}

output "log_group_name" {
  description = "Grupo de logs con los pedidos que revisa el WAF."
  value       = aws_cloudwatch_log_group.this.name
}

output "web_acl_regional_arn" {
  description = "ARN del WAF regional, que se asocia al stage de cada API de la región."
  value       = aws_wafv2_web_acl.regional.arn
}
