output "rol_name" {
  description = "Rol de la Lambda, que la llave de los datos personales deja descifrar."
  value       = module.funcion.rol_name
}

output "grupo_seguridad_id" {
  description = "Grupo de seguridad de la Lambda, que el RDS Proxy deja entrar. Sin red, null."
  value       = one(aws_security_group.this[*].id)
}

output "bucket_documentos_id" {
  description = "Bucket donde quedan el PDF, el XML y la constancia de cada venta."
  value       = module.documentos.bucket_id
}
