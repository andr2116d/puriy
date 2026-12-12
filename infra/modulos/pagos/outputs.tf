output "secreto_arn" {
  description = "Secreto con la llave de la pasarela de pagos."
  value       = aws_secretsmanager_secret.this.arn
}

output "llave_arn" {
  description = "Llave que cifra el secreto de la pasarela."
  value       = aws_kms_key.this.arn
}
