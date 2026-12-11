output "permisos_json" {
  description = "Política de la Lambda vincular-compras: calcular huellas y entrar a la base."
  value       = data.aws_iam_policy_document.permisos.json
}

output "variables_entorno" {
  description = "Variables de entorno de la Lambda vincular-compras."
  value       = local.variables_entorno
}
