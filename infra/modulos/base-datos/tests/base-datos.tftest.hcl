# Con el provider simulado, apply no crea nada en AWS: solo inventa los ID para poder compararlos.
mock_provider "aws" {
  # El provider revisa que estos atributos sean ARN de verdad.
  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_cloudwatch_log_group" {
    defaults = {
      arn = "arn:aws:logs:sa-east-1:123456789012:log-group:/aws/rds/instance/puriy-project-dev/postgresql"
    }
  }
}

variables {
  proyecto          = "puriy-project"
  entorno           = "dev"
  vpc_id            = "vpc-0123456789abcdef0"
  subred_ids        = ["subnet-0123456789abcdef0", "subnet-0fedcba9876543210"]
  clase_instancia   = "db.t4g.micro"
  almacenamiento_gb = 20
}

run "la_base_queda_privada_en_las_subredes_de_datos" {
  command = apply

  assert {
    condition     = !aws_db_instance.this.publicly_accessible
    error_message = "La base no debe tener una dirección pública."
  }

  assert {
    condition     = toset(aws_db_subnet_group.this.subnet_ids) == toset(var.subred_ids)
    error_message = "La base debe quedar solo en las subredes de datos que recibe el módulo."
  }

  assert {
    condition     = aws_db_instance.this.db_subnet_group_name == aws_db_subnet_group.this.name
    error_message = "La base debe usar el grupo de subredes del módulo."
  }

  assert {
    condition     = toset(aws_db_instance.this.vpc_security_group_ids) == toset([aws_security_group.this.id])
    error_message = "La base debe tener solo el grupo de seguridad del módulo."
  }

  assert {
    condition     = aws_security_group.this.vpc_id == var.vpc_id
    error_message = "El grupo de seguridad debe pertenecer a la VPC que recibe el módulo."
  }
}

run "usa_postgresql_18" {
  command = apply

  assert {
    condition     = aws_db_instance.this.engine == "postgres" && startswith(aws_db_instance.this.engine_version, "18")
    error_message = "La base debe ser PostgreSQL 18, la misma versión que se usa en local."
  }

  assert {
    condition     = aws_db_parameter_group.this.family == "postgres18"
    error_message = "Los parámetros deben ser los de PostgreSQL 18."
  }
}

run "los_datos_quedan_cifrados_con_la_llave_del_modulo" {
  command = apply

  assert {
    condition     = aws_db_instance.this.storage_encrypted && aws_db_instance.this.kms_key_id == aws_kms_key.this.arn
    error_message = "El disco de la base debe cifrarse con la llave del módulo."
  }

  assert {
    condition     = aws_kms_key.this.enable_key_rotation
    error_message = "La llave debe rotar sola cada año."
  }
}

run "las_conexiones_exigen_tls" {
  command = apply

  assert {
    condition     = aws_db_instance.this.parameter_group_name == aws_db_parameter_group.this.name
    error_message = "La base debe usar el grupo de parámetros del módulo."
  }

  assert {
    condition     = anytrue([for p in aws_db_parameter_group.this.parameter : p.name == "rds.force_ssl" && p.value == "1"])
    error_message = "La base debe rechazar las conexiones sin TLS."
  }
}

run "rds_crea_y_guarda_la_contrasena_del_administrador" {
  command = apply

  assert {
    condition     = aws_db_instance.this.manage_master_user_password
    error_message = "La contraseña del administrador debe crearla RDS y guardarla en Secrets Manager."
  }

  assert {
    condition     = aws_db_instance.this.master_user_secret_kms_key_id == aws_kms_key.this.arn
    error_message = "El secreto del administrador debe cifrarse con la llave del módulo."
  }
}

run "la_api_puede_entrar_con_iam_sin_contrasena" {
  command = apply

  assert {
    condition     = aws_db_instance.this.iam_database_authentication_enabled
    error_message = "La base debe aceptar tokens de IAM para que la API entre sin contraseña."
  }
}

run "los_logs_van_cifrados_a_cloudwatch" {
  command = apply

  assert {
    condition     = contains(aws_db_instance.this.enabled_cloudwatch_logs_exports, "postgresql")
    error_message = "La base debe enviar sus logs a CloudWatch."
  }

  assert {
    condition     = aws_cloudwatch_log_group.postgresql.kms_key_id == aws_kms_key.this.arn
    error_message = "Los logs de la base deben cifrarse con la llave del módulo."
  }
}
