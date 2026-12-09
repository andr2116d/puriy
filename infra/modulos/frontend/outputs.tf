output "bucket_id" {
  description = "Bucket de la web, donde el pipeline sube cada versión construida."
  value       = aws_s3_bucket.this.id
}

output "distribucion_id" {
  description = "Distribución de CloudFront, que el pipeline invalida después de subir la web."
  value       = aws_cloudfront_distribution.this.id
}

output "distribucion_arn" {
  description = "ARN de la distribución de CloudFront."
  value       = aws_cloudfront_distribution.this.arn
}

output "grupo_seguridad_cloudfront_id" {
  description = "Grupo que CloudFront crea en la VPC para su origen privado; el balanceador de la API lo deja entrar."
  value       = data.aws_security_group.cloudfront.id
}

output "url" {
  description = "Dirección de la web."
  value       = "https://${var.dominio}"
}
