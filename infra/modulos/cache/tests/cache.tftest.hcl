# Con el provider simulado, apply no crea nada en AWS: solo inventa los ID para poder compararlos.
mock_provider "aws" {
  # El simulador inventa texto al azar como JSON de las políticas; el provider exige un JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  # El provider revisa que estos atributos sean ARN de verdad.
  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  # Una contraseña con la forma que acepta ElastiCache, en lugar del texto al azar del simulador.
  mock_ephemeral "aws_secretsmanager_random_password" {
    defaults = {
      random_password = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
    }
  }

  mock_resource "aws_secretsmanager_secret" {
    defaults = {
      arn = "arn:aws:secretsmanager:sa-east-1:123456789012:secret:puriy-project-dev-cache-AbCdEf"
    }
  }
}

variables {
  proyecto                      = "puriy-project"
  entorno                       = "dev"
  vpc_id                        = "vpc-0123456789abcdef0"
  subred_ids                    = ["subnet-0123456789abcdef0", "subnet-0fedcba9876543210"]
  tipo_nodo                     = "cache.t4g.micro"
  nodos                         = 1
  proteccion_borrado_habilitada = true
}

run "la_cache_es_valkey_privada_en_las_subredes_de_datos" {
  command = apply

  assert {
    condition     = aws_elasticache_replication_group.this.engine == "valkey"
    error_message = "La caché debe ser Valkey."
  }

  assert {
    condition     = toset(aws_elasticache_subnet_group.this.subnet_ids) == toset(var.subred_ids) && aws_elasticache_replication_group.this.subnet_group_name == aws_elasticache_subnet_group.this.name
    error_message = "La caché debe quedar solo en las subredes de datos que recibe el módulo."
  }

  assert {
    condition     = toset(aws_elasticache_replication_group.this.security_group_ids) == toset([aws_security_group.this.id]) && aws_security_group.this.vpc_id == var.vpc_id
    error_message = "La caché debe tener solo el grupo de seguridad del módulo, en la VPC que recibe."
  }
}

run "habla_solo_por_tls_con_contrasena_y_guarda_cifrado" {
  command = apply

  assert {
    condition     = aws_elasticache_replication_group.this.transit_encryption_enabled && aws_elasticache_replication_group.this.transit_encryption_mode == "required"
    error_message = "La caché debe aceptar solo conexiones con TLS."
  }

  assert {
    condition     = aws_elasticache_replication_group.this.at_rest_encryption_enabled && aws_elasticache_replication_group.this.kms_key_id == aws_kms_key.this.arn
    error_message = "Lo guardado debe quedar cifrado con la llave del módulo."
  }

  assert {
    condition     = aws_elasticache_replication_group.this.auth_token_wo_version == 1 && aws_elasticache_replication_group.this.auth_token == null
    error_message = "La contraseña debe llegar como dato de solo escritura, para que no quede en el estado de Terraform."
  }
}

run "la_contrasena_vive_en_secrets_manager" {
  command = apply

  assert {
    condition     = aws_secretsmanager_secret.this.kms_key_id == aws_kms_key.this.arn && output.secreto_arn == aws_secretsmanager_secret.this.arn
    error_message = "La contraseña debe guardarse en un secreto cifrado con la llave del módulo, y el módulo debe dar su ARN."
  }

  assert {
    condition     = aws_secretsmanager_secret_version.this.secret_id == aws_secretsmanager_secret.this.id && aws_secretsmanager_secret_version.this.secret_string_wo_version == 1
    error_message = "La contraseña debe escribirse en el secreto una sola vez, como dato de solo escritura."
  }
}

run "sin_grupos_permitidos_nadie_entra" {
  command = apply

  assert {
    condition     = length(aws_vpc_security_group_ingress_rule.valkey) == 0
    error_message = "Sin grupos permitidos, la caché no debe aceptar conexiones."
  }
}

run "solo_los_grupos_permitidos_entran_al_puerto_de_valkey" {
  command = apply

  variables {
    grupos_permitidos_ids = { api = "sg-0api00000000000000" }
  }

  assert {
    condition = (
      aws_vpc_security_group_ingress_rule.valkey["api"].referenced_security_group_id == "sg-0api00000000000000"
      && aws_vpc_security_group_ingress_rule.valkey["api"].from_port == 6379
      && aws_vpc_security_group_ingress_rule.valkey["api"].to_port == 6379
      && aws_vpc_security_group_ingress_rule.valkey["api"].ip_protocol == "tcp"
    )
    error_message = "Solo los grupos permitidos deben llegar a la caché, y solo al puerto de Valkey."
  }
}

run "un_nodo_no_tiene_respaldo" {
  command = apply

  assert {
    condition     = aws_elasticache_replication_group.this.num_cache_clusters == 1 && !aws_elasticache_replication_group.this.automatic_failover_enabled && !aws_elasticache_replication_group.this.multi_az_enabled
    error_message = "Con un nodo no hay a quién pasar el trabajo si se cae."
  }
}

run "con_dos_nodos_otro_toma_el_lugar_si_uno_cae" {
  command = apply

  variables {
    nodos = 2
  }

  assert {
    condition     = aws_elasticache_replication_group.this.num_cache_clusters == 2 && aws_elasticache_replication_group.this.automatic_failover_enabled && aws_elasticache_replication_group.this.multi_az_enabled
    error_message = "Con dos nodos, la réplica en otra zona debe tomar el lugar de la principal si esta cae."
  }
}

run "rechaza_un_entorno_desconocido" {
  command = plan

  variables {
    entorno = "local"
  }

  expect_failures = [var.entorno]
}

run "rechaza_una_sola_subred" {
  command = plan

  variables {
    subred_ids = ["subnet-0123456789abcdef0"]
  }

  expect_failures = [var.subred_ids]
}

run "rechaza_un_tipo_que_no_es_de_elasticache" {
  command = plan

  variables {
    tipo_nodo = "db.t4g.micro"
  }

  expect_failures = [var.tipo_nodo]
}

run "sin_proteccion_el_nombre_del_secreto_queda_libre" {
  command = apply

  variables {
    proteccion_borrado_habilitada = false
  }

  assert {
    condition     = aws_secretsmanager_secret.this.recovery_window_in_days == 0
    error_message = "Sin protección, el entorno se vuelve a crear cada día y el nombre del secreto debe quedar libre al borrarlo."
  }
}

run "con_proteccion_el_secreto_se_puede_recuperar" {
  command = apply

  assert {
    condition     = aws_secretsmanager_secret.this.recovery_window_in_days == 7
    error_message = "Con protección, un secreto borrado debe poder recuperarse por 7 días."
  }
}
