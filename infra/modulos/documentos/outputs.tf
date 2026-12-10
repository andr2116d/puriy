output "bucket_id" {
  description = "Nombre del bucket de documentos, que la Lambda recibe en BUCKET_DOCUMENTOS."
  value       = aws_s3_bucket.this.id
}

output "bucket_arn" {
  description = "ARN del bucket de documentos."
  value       = aws_s3_bucket.this.arn
}

output "llave_arn" {
  description = "Llave que cifra los documentos y la credencial del proveedor."
  value       = aws_kms_key.this.arn
}

output "secreto_proveedor_arn" {
  description = "Secreto con la credencial del proveedor, que la Lambda recibe en PROVEEDOR_SECRETO."
  value       = aws_secretsmanager_secret.proveedor.arn
}

output "permisos_emitir_json" {
  description = "Política de la Lambda emitir-comprobante: escribir bajo ventas/ y leer la credencial."
  value       = data.aws_iam_policy_document.emitir.json
}
