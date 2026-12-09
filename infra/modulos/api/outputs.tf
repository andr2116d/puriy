output "balanceador_arn" {
  description = "Balanceador interno de la API, que CloudFront usa como origen privado."
  value       = aws_lb.this.arn
}

output "certificado_domain_name" {
  description = "Nombre que CloudFront debe usar para llamar al balanceador, el mismo de su certificado."
  value       = aws_acm_certificate.this.domain_name
}

output "grupo_seguridad_balanceador_id" {
  description = "Grupo de seguridad del balanceador."
  value       = aws_security_group.balanceador.id
}
