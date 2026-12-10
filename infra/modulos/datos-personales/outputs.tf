output "llave_cifrado_alias" {
  description = "Alias de la llave que cifra los datos de los pasajeros, que la API recibe en su configuración."
  value       = aws_kms_alias.cifrado.name
}

output "llave_huella_alias" {
  description = "Alias de la llave que calcula la huella de los documentos."
  value       = aws_kms_alias.huella.name
}

output "llave_cifrado_arn" {
  description = "ARN de la llave de cifrado."
  value       = aws_kms_key.cifrado.arn
}

output "llave_huella_arn" {
  description = "ARN de la llave de huellas."
  value       = aws_kms_key.huella.arn
}
