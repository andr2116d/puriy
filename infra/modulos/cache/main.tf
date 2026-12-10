locals {
  nombre = "${var.proyecto}-${var.entorno}"
  puerto = 6379
  # Para cambiar la contraseña se sube este número: se escribe una nueva en el secreto y en Valkey.
  version_contrasena = 1
}

data "aws_caller_identity" "this" {}

resource "aws_elasticache_subnet_group" "this" {
  name        = "${local.nombre}-cache"
  description = "Subredes de datos de ${local.nombre}, sin salida a internet."
  subnet_ids  = var.subred_ids

  tags = {
    Name = "${local.nombre}-cache"
  }
}

# Guarda búsquedas de pocos segundos: si se pierde, la API vuelve a la base, así que no lleva
# respaldos.
resource "aws_elasticache_replication_group" "this" {
  #checkov:skip=CKV_AWS_134:la caché guarda búsquedas de 15 segundos que se rehacen desde la base; un respaldo no sirve para nada
  #checkov:skip=CKV_AWS_31:la contraseña va en auth_token_wo, que Checkov no reconoce; es mejor que auth_token porque no queda en el estado de Terraform
  #checkov:skip=CKV2_AWS_50:Multi-AZ se decide por entorno con una variable: prod lo activa con dos nodos, y dev y qa no porque duplica el costo

  replication_group_id = "${local.nombre}-cache"
  description          = "Búsquedas recientes de ${local.nombre}."
  engine               = "valkey"
  engine_version       = var.version_motor
  node_type            = var.tipo_nodo
  num_cache_clusters   = var.nodos
  port                 = local.puerto

  automatic_failover_enabled = var.nodos > 1
  multi_az_enabled           = var.nodos > 1

  subnet_group_name  = aws_elasticache_subnet_group.this.name
  security_group_ids = [aws_security_group.this.id]

  at_rest_encryption_enabled = true
  kms_key_id                 = aws_kms_key.this.arn
  transit_encryption_enabled = true
  transit_encryption_mode    = "required"
  auth_token_wo              = ephemeral.aws_secretsmanager_random_password.this.random_password
  auth_token_wo_version      = local.version_contrasena

  snapshot_retention_limit   = 0
  auto_minor_version_upgrade = true

  tags = {
    Name = "${local.nombre}-cache"
  }
}
