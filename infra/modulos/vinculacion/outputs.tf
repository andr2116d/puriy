output "permisos_json" {
  description = "Política de la Lambda vincular-compras: calcular las huellas del correo y del documento."
  value       = data.aws_iam_policy_document.permisos.json
}

output "variables_entorno" {
  description = "Variables de entorno de la Lambda vincular-compras, además de las de la base que arma el módulo funcion."
  value       = { LLAVE_HUELLA = var.llave_huella.alias }
}

output "grupo_seguridad_id" {
  description = "Grupo de seguridad de la Lambda, que va en su red y que el RDS Proxy deja entrar. Sin red, null."
  value       = one(aws_security_group.this[*].id)
}
