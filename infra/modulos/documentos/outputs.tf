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

output "llave_firma_alias" {
  description = "Alias de la llave que firma el QR de los boletos, que reciben la Lambda que firma y la API que verifica."
  value       = aws_kms_alias.firma.name
}

output "llave_firma_arn" {
  description = "ARN de la llave que firma el QR de los boletos."
  value       = aws_kms_key.firma.arn
}

output "permisos_generar_boleto_json" {
  description = "Política de la Lambda generar-boleto: escribir bajo boletos/ y firmar el QR."
  value       = data.aws_iam_policy_document.generar_boleto.json
}

output "permisos_generar_manifiesto_json" {
  description = "Política de la Lambda generar-manifiesto: escribir bajo salidas/ y descifrar los datos de los pasajeros."
  value       = data.aws_iam_policy_document.generar_manifiesto.json
}

output "permisos_leer_para_correo_json" {
  description = "Política de la Lambda enviar-correo: leer los boletos y los archivos de cada venta, sin escribir nada."
  value       = data.aws_iam_policy_document.leer_para_correo.json
}
