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

output "zona_id" {
  description = "Zona de Route 53 de Puriy, donde cada entorno crea sus registros y valida sus certificados."
  value       = aws_route53_zone.this.zone_id
}

output "zona_name_servers" {
  description = "Servidores de nombres de la zona. Se copian en GoDaddy como registros NS de puriy para delegarle el subdominio."
  value       = aws_route53_zone.this.name_servers
}

output "repositorio_api_url" {
  description = "Repositorio de la imagen de la API, compartido por los tres entornos. El pipeline sube aquí cada imagen nueva."
  value       = aws_ecr_repository.api.repository_url
}

output "bucket_artefactos_id" {
  description = "Bucket donde el pipeline sube los zip de las Lambdas, compartido por los tres entornos."
  value       = aws_s3_bucket.artefactos.id
}

output "etiquetas_de_costo" {
  description = "Etiquetas por las que Facturación separa el gasto de Puriy y el de cada entorno."
  value       = sort([for etiqueta in aws_ce_cost_allocation_tag.this : etiqueta.tag_key])
}
