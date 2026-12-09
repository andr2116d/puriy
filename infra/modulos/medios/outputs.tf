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

output "permisos_redimensionar_json" {
  description = "Política con lo justo que necesita la función que crea los tamaños: leer los originales, escribir en fotos/ y usar la llave del bucket a través de S3."
  value       = data.aws_iam_policy_document.redimensionar.json
}

output "origen_fotos" {
  description = "Origen desde donde la web muestra las fotos, para su política de contenido."
  value       = "https://${aws_cloudfront_distribution.this.domain_name}"
}

output "origen_subida" {
  description = "Origen al que el navegador sube el original con el enlace firmado, para la política de contenido de la web."
  value       = "https://${aws_s3_bucket.this.id}.s3.${data.aws_region.this.region}.amazonaws.com"
}
