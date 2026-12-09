output "boveda_arn" {
  description = "ARN de la bóveda de respaldos del entorno, para recuperar una copia."
  value       = aws_backup_vault.this.arn
}

output "boveda_copia_arn" {
  description = "ARN de la bóveda en la otra región, o null si las copias quedan solo en São Paulo."
  value       = one(aws_backup_vault.copia[*].arn)
}

output "plan_id" {
  description = "ID del plan de respaldo, para correr una copia a pedido."
  value       = aws_backup_plan.this.id
}

output "rol_arn" {
  description = "ARN del rol que usa AWS Backup, para correr una copia a pedido con los mismos permisos."
  value       = aws_iam_role.this.arn
}

output "plan_reglas" {
  description = "Reglas del plan de respaldo, con su horario y su retención."
  value       = aws_backup_plan.this.rule
}
