output "nat_public_ips" {
  description = "IP públicas fijas con las que sale la red, las que se registran en la pasarela de pago."
  value       = module.red.nat_public_ips
}
