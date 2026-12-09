output "bucket_id" {
  description = "Bucket de las fotos, donde la API firma los enlaces de subida y la función deja los tamaños."
  value       = aws_s3_bucket.this.id
}

output "bucket_arn" {
  description = "ARN del bucket de las fotos, para dar permisos exactos sobre sus carpetas."
  value       = aws_s3_bucket.this.arn
}

output "llave_arn" {
  description = "Llave que cifra las fotos. Quien sube o lee una foto necesita usarla."
  value       = aws_kms_key.this.arn
}

output "distribucion_domain_name" {
  description = "Dirección de CloudFront con la que la web muestra las fotos."
  value       = aws_cloudfront_distribution.this.domain_name
}

output "distribucion_arn" {
  description = "ARN de la distribución de las fotos."
  value       = aws_cloudfront_distribution.this.arn
}
