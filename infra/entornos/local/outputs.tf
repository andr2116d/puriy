output "cognito_user_pool_endpoints" {
  description = "Emisor de los tokens de pasajeros y del personal, con el que la API revisa cada token."
  value       = module.identidad.user_pool_endpoints
}

output "cognito_cliente_ids" {
  description = "Cliente web de pasajeros y del personal, que la web usa para iniciar sesión."
  value       = module.identidad.cliente_ids
}

output "waf_web_acl_arn" {
  description = "WAF que la distribución de CloudFront del frontend debe usar."
  value       = module.proteccion.web_acl_arn
}
