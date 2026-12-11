output "user_pool_ids" {
  description = "ID de cada grupo de usuarios, por nombre: pasajeros y personal."
  value       = { for nombre, grupo in aws_cognito_user_pool.this : nombre => grupo.id }
}

output "user_pool_arns" {
  description = "ARN de cada grupo de usuarios, por nombre."
  value       = { for nombre, grupo in aws_cognito_user_pool.this : nombre => grupo.arn }
}

output "user_pool_endpoints" {
  description = "Endpoint de cada grupo de usuarios, por nombre, tal como lo da AWS: sin https://."
  value       = { for nombre, grupo in aws_cognito_user_pool.this : nombre => grupo.endpoint }
}

output "emisores" {
  description = "Emisor de los tokens de cada grupo de usuarios, por nombre, igual que el campo iss del token. La API lo usa para reconocer el token y bajar sus llaves públicas."
  value       = { for nombre, grupo in aws_cognito_user_pool.this : nombre => "https://${grupo.endpoint}" }
}

output "cliente_ids" {
  description = "ID del cliente web de cada grupo de usuarios, por nombre. Es público, porque la web lo necesita para iniciar sesión."
  value       = { for nombre, cliente in aws_cognito_user_pool_client.this : nombre => cliente.id }
}

output "grupo_seguridad_confirmacion_id" {
  description = "Grupo de seguridad del disparador que confirma las cuentas. El proxy de la base lo deja entrar. Sin red, null."
  value       = one(aws_security_group.confirmacion[*].id)
}

output "permisos_confirmacion_json" {
  description = "Política del disparador que confirma las cuentas: descifrar el registro con la llave de los datos personales. Sin llave, null."
  value       = var.llave_datos_arn == null ? null : data.aws_iam_policy_document.confirmacion.json
}
