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
