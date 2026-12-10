output "db_instance_arn" {
  description = "ARN de la base."
  value       = aws_db_instance.this.arn
}

output "db_instance_address" {
  description = "Dirección privada de la base, que solo resuelve dentro de la VPC."
  value       = aws_db_instance.this.address
}

output "db_instance_port" {
  description = "Puerto de PostgreSQL."
  value       = aws_db_instance.this.port
}

output "db_instance_resource_id" {
  description = "ID interno de la base, que forma parte del permiso rds-db:connect con el que la API entra por IAM."
  value       = aws_db_instance.this.resource_id
}

output "db_name" {
  description = "Nombre de la base de datos dentro de PostgreSQL."
  value       = aws_db_instance.this.db_name
}

output "secreto_administrador_arn" {
  description = "ARN del secreto de Secrets Manager con la contraseña del administrador, que RDS crea y rota."
  value       = one(aws_db_instance.this.master_user_secret[*].secret_arn)
}

output "grupo_seguridad_id" {
  description = "Grupo de seguridad de la base."
  value       = aws_security_group.this.id
}

output "llave_arn" {
  description = "ARN de la llave KMS que cifra la base, sus respaldos, el secreto y los logs."
  value       = aws_kms_key.this.arn
}

output "proxy" {
  description = "Dirección del RDS Proxy y su ID, que forma parte del permiso rds-db:connect de sus clientes. Sin clientes, null."
  value = local.con_proxy ? {
    endpoint           = aws_db_proxy.this[0].endpoint
    resource_id        = element(split(":", aws_db_proxy.this[0].arn), 6)
    grupo_seguridad_id = aws_security_group.proxy[0].id
  } : null
}
