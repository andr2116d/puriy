output "email_identity_arn" {
  description = "ARN de la identidad de SES del dominio. Cognito la usa para mandar sus correos desde el mismo dominio."
  value       = aws_sesv2_email_identity.this.arn
}

output "remitente" {
  description = "Dirección desde la que salen los correos del entorno."
  value       = "no-reply@${aws_sesv2_email_identity.this.email_identity}"
}
