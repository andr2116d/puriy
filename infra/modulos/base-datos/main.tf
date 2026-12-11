locals {
  nombre = "${var.proyecto}-${var.entorno}"
}

data "aws_caller_identity" "this" {}

data "aws_region" "this" {}

resource "aws_db_subnet_group" "this" {
  name        = "${local.nombre}-base-datos"
  description = "Subredes de datos de ${local.nombre}, sin salida a internet."
  subnet_ids  = var.subred_ids

  tags = {
    Name = "${local.nombre}-base-datos"
  }
}

resource "aws_db_parameter_group" "this" {
  name_prefix = "${local.nombre}-postgres18-"
  description = "Parámetros de PostgreSQL 18 de ${local.nombre}."
  family      = "postgres18"

  # RDS guarda este parámetro para aplicarse al reiniciar, aunque la base lo toma al crearse.
  parameter {
    name         = "rds.force_ssl"
    value        = "1"
    apply_method = "pending-reboot"
  }

  tags = {
    Name = "${local.nombre}-postgres18"
  }

  # Un grupo nuevo debe existir antes de soltar el anterior, porque la base no puede quedarse sin uno.
  lifecycle {
    create_before_destroy = true
  }
}

#trivy:ignore:AWS-0177 la protección contra borrado se decide por entorno con una variable: prod la activa, y dev y qa la apagan para poder rehacerse
resource "aws_db_instance" "this" {
  #checkov:skip=CKV_AWS_157:Multi-AZ se decide por entorno con una variable: prod lo activa, y dev y qa no porque duplica el costo
  #checkov:skip=CKV_AWS_293:la protección contra borrado se decide por entorno con una variable: prod la activa, y dev y qa la apagan para poder rehacerse

  identifier     = local.nombre
  engine         = "postgres"
  engine_version = var.version_motor
  instance_class = var.clase_instancia
  db_name        = "puriy"
  username       = "puriy_admin"

  manage_master_user_password         = true
  master_user_secret_kms_key_id       = aws_kms_key.this.arn
  iam_database_authentication_enabled = true

  allocated_storage = var.almacenamiento_gb
  storage_type      = "gp3"
  storage_encrypted = true
  kms_key_id        = aws_kms_key.this.arn

  db_subnet_group_name   = aws_db_subnet_group.this.name
  vpc_security_group_ids = [aws_security_group.this.id]
  publicly_accessible    = false
  multi_az               = var.multi_az
  parameter_group_name   = aws_db_parameter_group.this.name

  backup_retention_period    = var.retencion_respaldos_dias
  copy_tags_to_snapshot      = true
  skip_final_snapshot        = !var.proteccion_borrado_habilitada
  final_snapshot_identifier  = var.proteccion_borrado_habilitada ? "${local.nombre}-final" : null
  deletion_protection        = var.proteccion_borrado_habilitada
  auto_minor_version_upgrade = true

  enabled_cloudwatch_logs_exports = ["postgresql", "upgrade"]

  performance_insights_enabled          = true
  performance_insights_kms_key_id       = aws_kms_key.this.arn
  performance_insights_retention_period = 7
  monitoring_interval                   = 60
  monitoring_role_arn                   = aws_iam_role.monitoreo.arn

  tags = {
    Name = local.nombre
  }

  # Si RDS crea primero su grupo de logs, queda sin cifrar y sin vencimiento.
  depends_on = [aws_cloudwatch_log_group.postgresql, aws_cloudwatch_log_group.upgrade]
}
