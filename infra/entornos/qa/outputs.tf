output "nat_public_ips" {
  description = "IP públicas fijas con las que sale la red, las que se registran en la pasarela de pago."
  value       = module.red.nat_public_ips
}

output "db_instance_address" {
  description = "Dirección privada de la base, que solo resuelve dentro de la VPC."
  value       = module.base_datos.db_instance_address
}

output "secreto_administrador_arn" {
  description = "Secreto con la contraseña del administrador de la base, que RDS crea y rota."
  value       = module.base_datos.secreto_administrador_arn
}

output "cognito_emisores" {
  description = "Emisor de los tokens de pasajeros y del personal, con el que la API revisa cada token."
  value       = module.identidad.emisores
}

output "cognito_cliente_ids" {
  description = "Cliente web de pasajeros y del personal, que la web usa para iniciar sesión."
  value       = module.identidad.cliente_ids
}

output "waf_web_acl_arn" {
  description = "WAF que la distribución de CloudFront del frontend debe usar."
  value       = module.proteccion.web_acl_arn
}

output "web_url" {
  description = "Dirección de la web de este entorno."
  value       = module.frontend.url
}

output "web_bucket_id" {
  description = "Bucket donde el pipeline sube cada versión de la web."
  value       = module.frontend.bucket_id
}

output "web_distribucion_id" {
  description = "Distribución de CloudFront que el pipeline invalida después de subir la web."
  value       = module.frontend.distribucion_id
}

output "fotos_domain_name" {
  description = "Dirección de CloudFront donde se publican las fotos de los buses."
  value       = module.medios.distribucion_domain_name
}

output "tema_salidas_arn" {
  description = "Tema donde el trabajador publica los cambios de las salidas."
  value       = module.salidas.tema_arn
}

output "tema_alarmas_arn" {
  description = "Tema donde avisan las alarmas del entorno. Se le suscribe a mano un correo o un chat para recibirlas."
  value       = module.observacion.tema_alarmas_arn
}

output "url_avisos_pago" {
  description = "Dirección donde la pasarela manda sus avisos de pago, con POST."
  value       = module.avisos_pago.url_avisos
}
