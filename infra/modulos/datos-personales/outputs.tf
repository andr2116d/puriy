output "llave_cifrado_alias" {
  description = "Alias de la llave que cifra los datos de los pasajeros, que la API recibe en su configuración."
  value       = aws_kms_alias.cifrado.name
}

output "llave_cifrado_arn" {
  description = "ARN de la llave de cifrado."
  value       = aws_kms_key.cifrado.arn
}
