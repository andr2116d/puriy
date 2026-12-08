output "vpc_id" {
  description = "ID de la VPC."
  value       = aws_vpc.this.id
}

output "vpc_cidr_block" {
  description = "Rango de direcciones de la VPC."
  value       = aws_vpc.this.cidr_block
}

output "subred_publica_ids" {
  description = "Subredes públicas, una por zona, para el balanceador y los NAT."
  value       = [for subred in aws_subnet.publica : subred.id]
}

output "subred_privada_ids" {
  description = "Subredes privadas, una por zona, para ECS y las Lambdas. Salen a internet solo por el NAT."
  value       = [for subred in aws_subnet.privada : subred.id]
}

output "subred_privada_cidr_blocks" {
  description = "Rangos de las subredes privadas, para abrir la base de datos o la caché solo a ellas."
  value       = [for subred in aws_subnet.privada : subred.cidr_block]
}

output "subred_datos_ids" {
  description = "Subredes de datos, una por zona, para RDS y ElastiCache. No tienen ninguna salida fuera de la VPC."
  value       = [for subred in aws_subnet.datos : subred.id]
}

output "nat_public_ips" {
  description = "IP públicas fijas con las que sale la red, para que un servicio externo como la pasarela de pago las admita."
  value       = [for ip in aws_eip.nat : ip.public_ip]
}

output "flow_log_id" {
  description = "ID del registro del tráfico de la VPC."
  value       = aws_flow_log.this.id
}
