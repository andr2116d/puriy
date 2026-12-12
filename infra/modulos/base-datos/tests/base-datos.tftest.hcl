# Con el provider simulado, apply no crea nada en AWS: solo inventa los ID para poder compararlos.
mock_provider "aws" {
  # El simulador inventa texto al azar como JSON de las políticas; el provider exige un JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  mock_data "aws_caller_identity" {
    defaults = {
      account_id = "123456789012"
    }
  }

  mock_data "aws_region" {
    defaults = {
      region = "sa-east-1"
    }
  }

  # El provider revisa que estos atributos sean ARN de verdad.
  # AWS siempre llama default al grupo de destinos del proxy; el simulador inventaría un nombre que a
  # veces empieza con un número, y el provider lo rechaza.
  mock_resource "aws_db_proxy_default_target_group" {
    defaults = {
      name = "default"
    }
  }

  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_iam_role" {
    defaults = {
      arn = "arn:aws:iam::123456789012:role/puriy-project-dev-base-datos-monitoreo"
    }
  }

  mock_resource "aws_db_proxy" {
    defaults = {
      arn      = "arn:aws:rds:sa-east-1:123456789012:db-proxy:prx-0123456789abcdef0"
      endpoint = "puriy-project-dev.proxy-abc.sa-east-1.rds.amazonaws.com"
    }
  }

  mock_resource "aws_db_instance" {
    defaults = {
      resource_id = "db-ABCDEFGHIJKLMNOPQRSTUVWXYZ"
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

  assert {
    condition     = anytrue([for p in aws_db_parameter_group.this.parameter : p.name == "rds.force_ssl" && p.apply_method == "pending-reboot"])
    error_message = "Forzar TLS debe declararse como RDS lo guarda, al reiniciar; si no, cada plan intenta cambiarlo."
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

run "el_rendimiento_de_las_consultas_se_mide_y_queda_cifrado" {
  command = apply

  assert {
    condition     = aws_db_instance.this.performance_insights_enabled
    error_message = "La base debe medir qué consultas la cargan con Performance Insights."
  }

  assert {
    condition     = aws_db_instance.this.performance_insights_kms_key_id == aws_kms_key.this.arn
    error_message = "Las mediciones de Performance Insights deben cifrarse con la llave del módulo."
  }

  assert {
    condition     = aws_db_instance.this.performance_insights_retention_period == 7
    error_message = "Performance Insights debe guardar 7 días, el plazo que no se cobra."
  }
}

run "el_monitoreo_mejorado_mide_cada_minuto_con_su_propio_rol" {
  command = apply

  assert {
    condition     = aws_db_instance.this.monitoring_interval == 60
    error_message = "El monitoreo mejorado debe medir el sistema operativo de la base cada minuto."
  }

  assert {
    condition     = aws_db_instance.this.monitoring_role_arn == aws_iam_role.monitoreo.arn
    error_message = "El monitoreo mejorado debe usar el rol del módulo."
  }
}

run "nadie_entra_mientras_no_haya_grupos_permitidos" {
  command = apply

  assert {
    condition     = length(aws_vpc_security_group_ingress_rule.postgres) == 0
    error_message = "Sin grupos permitidos, la base no debe aceptar ninguna conexión."
  }
}

run "solo_los_grupos_permitidos_entran_y_solo_a_postgresql" {
  command = apply

  variables {
    grupos_permitidos_ids = { api = "sg-0aaaaaaaaaaaaaaaa", trabajador = "sg-0bbbbbbbbbbbbbbbb" }
  }

  assert {
    condition     = toset([for r in aws_vpc_security_group_ingress_rule.postgres : r.referenced_security_group_id]) == toset(values(var.grupos_permitidos_ids))
    error_message = "Debe haber una regla de entrada por cada grupo permitido, y ninguna más."
  }

  assert {
    condition     = alltrue([for r in aws_vpc_security_group_ingress_rule.postgres : r.ip_protocol == "tcp" && r.from_port == 5432 && r.to_port == 5432])
    error_message = "Los grupos permitidos solo deben poder llegar al puerto de PostgreSQL."
  }

  assert {
    condition     = alltrue([for r in aws_vpc_security_group_ingress_rule.postgres : r.cidr_ipv4 == null && r.cidr_ipv6 == null])
    error_message = "La entrada debe abrirse por grupo de seguridad, nunca por rango de direcciones."
  }
}

run "sin_clientes_no_hay_proxy" {
  command = apply

  assert {
    condition     = length(aws_db_proxy.this) == 0 && output.proxy == null
    error_message = "El proxy cobra por hora: sin quien lo use no debe existir."
  }
}

run "las_lambdas_entran_por_el_proxy_con_iam_y_tls" {
  command = apply

  variables {
    clientes_proxy_ids = { emitir-comprobante = "sg-0lambda000000000" }
  }

  assert {
    condition     = one(aws_db_proxy.this).engine_family == "POSTGRESQL" && one(aws_db_proxy.this).require_tls && one(aws_db_proxy.this).default_auth_scheme == "IAM_AUTH"
    error_message = "El proxy debe exigir TLS y entrar a la base con IAM, sin contraseñas guardadas."
  }

  assert {
    condition     = toset(one(aws_db_proxy.this).vpc_subnet_ids) == toset(var.subred_ids) && one(aws_db_proxy_target.this).db_instance_identifier == aws_db_instance.this.identifier
    error_message = "El proxy debe vivir en las subredes de datos y apuntar a la base."
  }

  assert {
    condition     = aws_vpc_security_group_ingress_rule.proxy_clientes["emitir-comprobante"].referenced_security_group_id == "sg-0lambda000000000" && aws_vpc_security_group_ingress_rule.postgres_desde_proxy[0].referenced_security_group_id == aws_security_group.proxy[0].id
    error_message = "Solo los clientes declarados entran al proxy, y la base acepta al proxy."
  }

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.proxy.statement :
      declaracion.actions == toset(["rds-db:connect"]) && declaracion.resources == toset(["arn:aws:rds-db:sa-east-1:123456789012:dbuser:db-ABCDEFGHIJKLMNOPQRSTUVWXYZ/puriy_api"])
    ])
    error_message = "El proxy solo debe entrar a la base como los usuarios declarados."
  }

  assert {
    condition     = output.proxy.endpoint == "puriy-project-dev.proxy-abc.sa-east-1.rds.amazonaws.com" && output.proxy.resource_id == "prx-0123456789abcdef0"
    error_message = "El módulo debe dar la dirección del proxy y su ID, que forma parte del permiso rds-db:connect de sus clientes."
  }
}

run "rechaza_una_version_distinta_de_18" {
  command = plan

  variables {
    version_motor = "17.6"
  }

  expect_failures = [var.version_motor]
}

run "rechaza_una_sola_subred" {
  command = plan

  variables {
    subred_ids = ["subnet-0123456789abcdef0"]
  }

  expect_failures = [var.subred_ids]
}

run "rechaza_la_base_sin_respaldos" {
  command = plan

  variables {
    retencion_respaldos_dias = 0
  }

  expect_failures = [var.retencion_respaldos_dias]
}

run "rechaza_un_disco_menor_a_20_gb" {
  command = plan

  variables {
    almacenamiento_gb = 10
  }

  expect_failures = [var.almacenamiento_gb]
}

run "rechaza_una_clase_que_no_es_de_rds" {
  command = plan

  variables {
    clase_instancia = "t4g.micro"
  }

  expect_failures = [var.clase_instancia]
}

run "rechaza_un_entorno_desconocido" {
  command = plan

  variables {
    entorno = "staging"
  }

  expect_failures = [var.entorno]
}

run "solo_el_monitoreo_de_rds_de_esta_base_asume_su_rol" {
  command = apply

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.confianza_monitoreo.statement :
      declaracion.actions == toset(["sts:AssumeRole"]) && alltrue([
        for principal in declaracion.principals : principal.type == "Service" && principal.identifiers == toset(["monitoring.rds.amazonaws.com"])
      ])
    ])
    error_message = "El rol de monitoreo solo debe poder asumirlo el servicio de monitoreo de RDS."
  }

  assert {
    condition = anytrue(flatten([
      for declaracion in data.aws_iam_policy_document.confianza_monitoreo.statement : [
        for condicion in declaracion.condition :
        condicion.variable == "aws:SourceArn" && condicion.values == tolist(["arn:aws:rds:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:db:puriy-project-dev"])
      ]
    ]))
    error_message = "El rol de monitoreo solo debe asumirse en nombre de esta base, no de otra de la cuenta."
  }
}

run "el_rol_de_monitoreo_solo_escribe_sus_metricas" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.permisos_monitoreo.statement : [
        for accion in declaracion.actions : startswith(accion, "logs:") && !strcontains(accion, "*")
      ]
    ]))
    error_message = "El rol de monitoreo solo debe tener acciones de CloudWatch Logs, sin comodines."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.permisos_monitoreo.statement : [
        for recurso in declaracion.resources : strcontains(recurso, ":log-group:RDSOSMetrics")
      ]
    ]))
    error_message = "El rol de monitoreo solo debe escribir en el grupo de logs de las métricas de RDS."
  }
}

run "prod_queda_en_dos_zonas_y_protegida_contra_borrado" {
  command = apply

  variables {
    entorno                       = "prod"
    multi_az                      = true
    proteccion_borrado_habilitada = true
    retencion_respaldos_dias      = 35
  }

  assert {
    condition     = aws_db_instance.this.multi_az
    error_message = "En prod la base debe tener una copia en espera en otra zona."
  }

  assert {
    condition     = aws_db_instance.this.deletion_protection
    error_message = "En prod la base no debe poder borrarse sin quitar antes la protección."
  }

  assert {
    condition     = aws_db_instance.this.backup_retention_period == 35
    error_message = "La base debe guardar los respaldos los días que recibe el módulo."
  }
}

run "al_borrarse_deja_un_snapshot_final_con_nombre_propio" {
  command = apply

  assert {
    condition     = !aws_db_instance.this.skip_final_snapshot
    error_message = "Borrar la base debe dejar un snapshot final."
  }

  assert {
    condition     = startswith(aws_db_instance.this.final_snapshot_identifier, "puriy-project-dev-")
    error_message = "El snapshot final debe llevar el nombre del proyecto y del entorno."
  }

  assert {
    condition     = aws_db_instance.this.copy_tags_to_snapshot
    error_message = "Los snapshots deben llevar las etiquetas de la base para saber de qué entorno son."
  }
}

run "la_llave_sobrevive_a_la_base_para_abrir_el_snapshot_final" {
  command = apply

  assert {
    condition     = aws_kms_key.this.deletion_window_in_days == 30
    error_message = "La llave debe esperar el máximo antes de borrarse, porque sin ella el snapshot final no se puede abrir."
  }
}

run "rechaza_un_grupo_permitido_con_dos_nombres" {
  command = plan

  variables {
    grupos_permitidos_ids = { api = "sg-0aaaaaaaaaaaaaaaa", otra = "sg-0aaaaaaaaaaaaaaaa" }
  }

  expect_failures = [var.grupos_permitidos_ids]
}

run "rechaza_un_nombre_de_grupo_con_mayusculas" {
  command = plan

  variables {
    grupos_permitidos_ids = { Api = "sg-0aaaaaaaaaaaaaaaa" }
  }

  expect_failures = [var.grupos_permitidos_ids]
}

run "acepta_los_limites_justos" {
  command = plan

  variables {
    version_motor            = "18.1"
    almacenamiento_gb        = 20
    retencion_respaldos_dias = 1
  }

  assert {
    condition     = aws_db_instance.this.engine_version == "18.1" && aws_db_instance.this.allocated_storage == 20 && aws_db_instance.this.backup_retention_period == 1
    error_message = "Una versión menor de 18, 20 GB de disco y 1 día de respaldos deben aceptarse tal cual."
  }
}

run "rechaza_una_version_que_solo_empieza_con_18" {
  command = plan

  variables {
    version_motor = "180"
  }

  expect_failures = [var.version_motor]
}

run "rechaza_mas_respaldos_de_los_que_permite_rds" {
  command = plan

  variables {
    retencion_respaldos_dias = 36
  }

  expect_failures = [var.retencion_respaldos_dias]
}

run "sin_proteccion_se_borra_sin_copia_final" {
  command = apply

  variables {
    proteccion_borrado_habilitada = false
  }

  assert {
    condition     = aws_db_instance.this.skip_final_snapshot && aws_db_instance.this.final_snapshot_identifier == null
    error_message = "Sin protección, el entorno se destruye cada noche: una copia final con nombre fijo haría fallar el segundo borrado."
  }
}

run "con_proteccion_deja_una_copia_final" {
  command = apply

  assert {
    condition     = !aws_db_instance.this.skip_final_snapshot && aws_db_instance.this.final_snapshot_identifier == "puriy-project-dev-final"
    error_message = "Con protección, borrar la base debe dejar una copia final."
  }
}
