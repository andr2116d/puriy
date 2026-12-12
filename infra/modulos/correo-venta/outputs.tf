output "permisos_json" {
  description = "Política de la Lambda enviar-correo: leer los boletos y el comprobante, mandar el correo y descifrar los datos de la venta."
  value       = data.aws_iam_policy_document.permisos.json
}

output "variables_entorno" {
  description = "Variables de entorno de la Lambda enviar-correo."
  value       = local.variables_entorno
}
