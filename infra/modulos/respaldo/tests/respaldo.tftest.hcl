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
  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_iam_role" {
    defaults = {
      arn = "arn:aws:iam::123456789012:role/puriy-project-dev-respaldo"
    }
  }

  mock_resource "aws_backup_vault" {
    defaults = {
      arn = "arn:aws:backup:sa-east-1:123456789012:backup-vault:puriy-project-dev-respaldo"
    }
  }
}

variables {
  proyecto              = "puriy-project"
  entorno               = "dev"
  retencion_diaria_dias = 7
}

run "la_boveda_queda_cifrada_con_su_propia_llave" {
  command = apply

  # El plan vive en global, cuyo provider etiqueta todo con Entorno = global; el rol del respaldo
  # solo usa llaves con la etiqueta de su entorno.
  assert {
    condition = alltrue([
      for etiquetas in [aws_kms_key.this.tags, aws_backup_vault.this.tags, aws_backup_plan.this.tags, aws_iam_role.this.tags] :
      etiquetas["Entorno"] == "dev"
    ])
    error_message = "La llave, la bóveda, el plan y el rol deben llevar la etiqueta del entorno que respaldan."
  }

  assert {
    condition     = aws_backup_vault.this.name == "puriy-project-dev-respaldo" && aws_backup_vault.this.kms_key_arn == aws_kms_key.this.arn
    error_message = "La bóveda debe llevar el nombre del entorno y cifrarse con su propia llave."
  }

  assert {
    condition     = aws_kms_key.this.enable_key_rotation && aws_kms_key.this.deletion_window_in_days == 30
    error_message = "La llave de la bóveda debe rotar y esperar el máximo antes de borrarse, porque sin ella no se recupera ninguna copia."
  }
}

run "copia_la_base_cada_dia_y_la_guarda_lo_pedido" {
  command = apply

  assert {
    condition = (
      one([for regla in aws_backup_plan.this.rule : regla if regla.rule_name == "diaria"]).schedule == "cron(0 8 * * ? *)"
      && one(one([for regla in aws_backup_plan.this.rule : regla if regla.rule_name == "diaria"]).lifecycle).delete_after == 7
      && one([for regla in aws_backup_plan.this.rule : regla if regla.rule_name == "diaria"]).target_vault_name == aws_backup_vault.this.name
    )
    error_message = "La copia diaria debe correr a las 3 de la mañana de Lima, en la bóveda del entorno, y guardarse los días pedidos."
  }

  assert {
    condition = (
      aws_backup_selection.this.resources == toset(["arn:aws:rds:sa-east-1:123456789012:db:*"])
      && one(one(aws_backup_selection.this.condition).string_equals).key == "aws:ResourceTag/Entorno"
      && one(one(aws_backup_selection.this.condition).string_equals).value == "dev"
      && aws_backup_selection.this.iam_role_arn == aws_iam_role.this.arn
    )
    error_message = "El plan solo debe copiar las bases con la etiqueta del entorno, con el rol propio del respaldo."
  }

  assert {
    condition     = length([for regla in aws_backup_plan.this.rule : regla if regla.rule_name == "semanal"]) == 0 && length(aws_backup_vault.copia) == 0
    error_message = "Sin retención semanal ni región de copia, no debe haber copia semanal ni bóveda en otra región."
  }
}

run "prod_guarda_copias_semanales_y_las_lleva_a_otra_region" {
  command = apply

  variables {
    entorno                = "prod"
    retencion_diaria_dias  = 35
    retencion_semanal_dias = 185
    region_copia           = "us-east-1"
  }

  assert {
    condition = (
      one([for regla in aws_backup_plan.this.rule : regla if regla.rule_name == "semanal"]).schedule == "cron(0 9 ? * SUN *)"
      && one(one([for regla in aws_backup_plan.this.rule : regla if regla.rule_name == "semanal"]).lifecycle).delete_after == 185
    )
    error_message = "La copia semanal debe correr los domingos y guardarse 185 días."
  }

  assert {
    condition     = aws_kms_key.copia[0].tags["Entorno"] == "prod" && aws_backup_vault.copia[0].tags["Entorno"] == "prod"
    error_message = "La llave de la copia debe llevar la etiqueta de prod, porque el rol del respaldo solo da permiso sobre llaves de su entorno."
  }

  assert {
    condition     = aws_backup_vault.copia[0].region == "us-east-1" && aws_kms_key.copia[0].region == "us-east-1" && aws_backup_vault.copia[0].kms_key_arn == aws_kms_key.copia[0].arn
    error_message = "La copia en otra región debe ir a una bóveda de us-east-1 cifrada con su propia llave de esa región."
  }

  assert {
    condition = alltrue([
      for regla in aws_backup_plan.this.rule :
      one(regla.copy_action).destination_vault_arn == aws_backup_vault.copia[0].arn
      && one(one(regla.copy_action).lifecycle).delete_after == one(regla.lifecycle).delete_after
    ])
    error_message = "Cada copia debe llegar también a us-east-1 y guardarse allí lo mismo que en São Paulo."
  }
}

run "el_respaldo_tiene_su_propio_rol_que_solo_asume_aws_backup" {
  command = apply

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.confianza.statement :
      declaracion.actions == toset(["sts:AssumeRole"])
      && one(declaracion.principals).identifiers == toset(["backup.amazonaws.com"])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:SourceAccount" && condicion.values == tolist(["123456789012"])])
    ])
    error_message = "Solo AWS Backup de esta cuenta debe poder asumir el rol del respaldo."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.permisos.statement : [
        for accion in declaracion.actions : !strcontains(accion, "*")
      ]
    ]))
    error_message = "El rol del respaldo no debe usar comodines en las acciones."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.permisos.statement : [
        for recurso in declaracion.resources : recurso != "*"
      ]
    ]))
    error_message = "El rol del respaldo solo debe tocar las bases, sus instantáneas y sus bóvedas."
  }

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.permisos.statement :
      anytrue([for condicion in declaracion.condition : condicion.variable == "aws:ResourceTag/Entorno" && condicion.values == tolist(["dev"])])
      || anytrue([for condicion in declaracion.condition : condicion.variable == "kms:ResourceAliases" && condicion.values == tolist(["alias/aws/backup"])])
      if anytrue([for recurso in declaracion.resources : strcontains(recurso, ":db:") || strcontains(recurso, ":key/")])
    ])
    error_message = "El rol del respaldo de dev solo debe copiar bases y usar llaves con la etiqueta de dev, salvo la llave administrada de AWS Backup."
  }

  # AWS Backup consulta su llave administrada aunque la bóveda use una propia; solo esa, por su alias.
  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.permisos.statement :
      declaracion.actions == toset(["kms:DescribeKey"])
      && anytrue([for condicion in declaracion.condition : condicion.test == "ForAnyValue:StringEquals" && condicion.variable == "kms:ResourceAliases" && condicion.values == tolist(["alias/aws/backup"])])
    ])
    error_message = "El rol debe poder leer la llave administrada de AWS Backup, y ninguna otra sin la etiqueta del entorno."
  }

  # AWS Backup busca las instantáneas de la base pidiéndolas por la base misma.
  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.permisos.statement :
      contains(declaracion.actions, "rds:DescribeDBSnapshots") && contains(declaracion.resources, "arn:aws:rds:sa-east-1:123456789012:db:*")
    ])
    error_message = "El rol debe poder listar las instantáneas de la base del entorno."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.permisos.statement :
      contains(declaracion.actions, "rds:DeleteDBSnapshot") && declaracion.resources == toset(["arn:aws:rds:sa-east-1:123456789012:snapshot:awsbackup:*"])
    ])
    error_message = "El rol solo debe borrar las instantáneas que crea AWS Backup, nunca las de otros."
  }
}

run "rechaza_una_retencion_semanal_mas_corta_que_una_semana" {
  command = plan

  variables {
    retencion_semanal_dias = 3
  }

  expect_failures = [var.retencion_semanal_dias]
}

run "rechaza_el_entorno_local" {
  command = plan

  variables {
    entorno = "local"
  }

  expect_failures = [var.entorno]
}

run "rechaza_una_retencion_diaria_de_cero_dias" {
  command = plan

  variables {
    retencion_diaria_dias = 0
  }

  expect_failures = [var.retencion_diaria_dias]
}
