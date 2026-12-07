output "bucket_estado_id" {
  description = "Bucket donde se guarda el estado de Terraform de todos los entornos."
  value       = aws_s3_bucket.estado.id
}

output "rol_plan_arn" {
  description = "Rol que GitHub Actions asume para el plan de Terraform."
  value       = aws_iam_role.plan.arn
}

output "roles_despliegue_arn" {
  description = "Rol que GitHub Actions asume para desplegar cada entorno."
  value       = { for entorno, rol in aws_iam_role.despliegue : entorno => rol.arn }
}
