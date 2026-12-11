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

output "tiempo_real_dominios" {
  description = "Direcciones de AppSync Events de LocalStack, la de publicar y la del WebSocket."
  value = {
    http        = module.tiempo_real.dominio_http
    tiempo_real = module.tiempo_real.dominio_tiempo_real
  }
}

output "url_avisos_pago" {
  description = "Dirección de LocalStack donde se mandan los avisos de pago simulados, con POST."
  value       = module.avisos_pago.url_avisos
}
