output "user_pool_ids" {
  description = "ID de cada grupo de usuarios, por nombre: pasajeros y personal."
  value       = { for nombre, grupo in aws_cognito_user_pool.this : nombre => grupo.id }
}

output "user_pool_arns" {
  description = "ARN de cada grupo de usuarios, por nombre."
  value       = { for nombre, grupo in aws_cognito_user_pool.this : nombre => grupo.arn }
}

output "user_pool_endpoints" {
  description = "Emisor de los tokens de cada grupo de usuarios, por nombre. La API lo usa para leer las llaves públicas y revisar la firma."
  value       = { for nombre, grupo in aws_cognito_user_pool.this : nombre => grupo.endpoint }
}

output "cliente_ids" {
  description = "ID del cliente web de cada grupo de usuarios, por nombre. Es público, porque la web lo necesita para iniciar sesión."
  value       = { for nombre, cliente in aws_cognito_user_pool_client.this : nombre => cliente.id }
}
