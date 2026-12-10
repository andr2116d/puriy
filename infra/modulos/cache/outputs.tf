output "direccion" {
  description = "Dirección privada del nodo principal, que solo resuelve dentro de la VPC."
  value       = aws_elasticache_replication_group.this.primary_endpoint_address
}

output "puerto" {
  description = "Puerto de Valkey."
  value       = local.puerto
}

output "secreto_arn" {
  description = "ARN del secreto de Secrets Manager con la contraseña de Valkey."
  value       = aws_secretsmanager_secret.this.arn
}

output "llave_arn" {
  description = "ARN de la llave KMS que cifra la caché y su contraseña."
  value       = aws_kms_key.this.arn
}

output "grupo_seguridad_id" {
  description = "Grupo de seguridad de la caché."
  value       = aws_security_group.this.id
}
