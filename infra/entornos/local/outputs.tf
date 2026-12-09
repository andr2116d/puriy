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

output "fotos_domain_name" {
  description = "Dirección de CloudFront de LocalStack donde se publican las fotos de los buses."
  value       = module.medios.distribucion_domain_name
}

output "tema_salidas_arn" {
  description = "Tema donde el trabajador publica los cambios de las salidas."
  value       = module.salidas.tema_arn
}
