output "permisos_json" {
  description = "Política para entrar a la base por el proxy como puriy_api, que se suma a la de la Lambda."
  value       = data.aws_iam_policy_document.permisos.json
}

output "variables_entorno" {
  description = "Variables de entorno con las que la Lambda llega a PostgreSQL."
  value       = local.variables_entorno
}

output "grupo_seguridad_id" {
  description = "Grupo de seguridad de la Lambda, que va en su red y que el RDS Proxy deja entrar. Sin red, null."
  value       = one(aws_security_group.this[*].id)
}
