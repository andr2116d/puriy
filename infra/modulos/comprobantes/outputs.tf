output "permisos_json" {
  description = "Política de la Lambda emitir-comprobante: escribir los documentos, leer la credencial del proveedor, descifrar los datos de la venta y entrar a la base."
  value       = data.aws_iam_policy_document.permisos.json
}

output "variables_entorno" {
  description = "Variables de entorno de la Lambda emitir-comprobante."
  value       = local.variables_entorno
}
