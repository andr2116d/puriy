mock_provider "aws" {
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

  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_secretsmanager_secret" {
    defaults = {
      arn = "arn:aws:secretsmanager:sa-east-1:123456789012:secret:puriy-project-dev-culqi-AbCdEf"
    }
  }

  mock_ephemeral "aws_secretsmanager_random_password" {
    defaults = {
      random_password = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
    }
  }
}

variables {
  proyecto                      = "puriy-project"
  entorno                       = "dev"
  rol_api_name                  = "puriy-project-dev-api-tarea"
  proteccion_borrado_habilitada = true
}

run "la_llave_de_la_pasarela_se_cifra_con_una_llave_propia_que_rota" {
  command = apply

  assert {
    condition     = aws_secretsmanager_secret.this.name == "puriy-project-dev-culqi"
    error_message = "El secreto debe llevar el nombre del entorno, que es lo único que su rol puede tocar."
  }

  assert {
    condition     = aws_secretsmanager_secret.this.kms_key_id == aws_kms_key.this.arn && aws_kms_key.this.enable_key_rotation
    error_message = "El secreto debe cifrarse con una llave propia que rota."
  }
}

run "la_api_solo_lee_ese_secreto" {
  command = apply

  assert {
    condition = alltrue([
      for sentencia in data.aws_iam_policy_document.leer.statement :
      !contains(sentencia.resources, "*") && alltrue([for accion in sentencia.actions : !strcontains(accion, "*")])
    ])
    error_message = "La API debe tener acciones y recursos exactos."
  }

  assert {
    condition     = length(aws_iam_role_policy.leer) == 1
    error_message = "El permiso debe ir al rol de la tarea de la API."
  }
}

run "sin_tarea_de_la_api_no_se_da_el_permiso" {
  command = plan

  variables {
    entorno      = "local"
    rol_api_name = null
  }

  assert {
    condition     = length(aws_iam_role_policy.leer) == 0
    error_message = "En local no hay rol de la API al que dar el permiso."
  }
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
