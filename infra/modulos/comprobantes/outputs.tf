output "permisos_json" {
  description = "Política de la Lambda emitir-comprobante: escribir los documentos, leer la credencial del proveedor, descifrar los datos de la venta y entrar a la base."
  value       = data.aws_iam_policy_document.permisos.json
}

output "variables_entorno" {
  description = "Variables de entorno de la Lambda emitir-comprobante."
  value       = local.variables_entorno
}

output "grupo_seguridad_id" {
  description = "Grupo de seguridad de la Lambda, que va en su red y que el RDS Proxy deja entrar. Sin red, null."
  value       = one(aws_security_group.this[*].id)
}
