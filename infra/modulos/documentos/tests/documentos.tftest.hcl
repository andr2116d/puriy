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

  mock_data "aws_region" {
    defaults = {
      region = "sa-east-1"
    }
  }

  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_s3_bucket" {
    defaults = {
      arn = "arn:aws:s3:::puriy-project-dev-documentos-123456789012"
    }
  }

  mock_resource "aws_secretsmanager_secret" {
    defaults = {
      arn = "arn:aws:secretsmanager:sa-east-1:123456789012:secret:puriy-project-dev-proveedor-comprobantes-AbCdEf"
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
  proteccion_borrado_habilitada = true
}

run "el_bucket_es_privado_y_se_cifra_con_una_llave_propia_que_rota" {
  command = apply

  assert {
    condition     = aws_s3_bucket.this.bucket == "puriy-project-dev-documentos-123456789012"
    error_message = "El bucket debe llevar el entorno y la cuenta en el nombre, que es único en todo AWS."
  }

  assert {
    condition = alltrue([
      aws_s3_bucket_public_access_block.this.block_public_acls, aws_s3_bucket_public_access_block.this.block_public_policy,
      aws_s3_bucket_public_access_block.this.ignore_public_acls, aws_s3_bucket_public_access_block.this.restrict_public_buckets,
    ])
    error_message = "Los comprobantes llevan datos de personas: el bucket no se publica nunca."
  }

  assert {
    condition     = one(aws_s3_bucket_server_side_encryption_configuration.this.rule).apply_server_side_encryption_by_default[0].kms_master_key_id == aws_kms_key.this.arn && aws_kms_key.this.enable_key_rotation
    error_message = "Cada archivo debe cifrarse con la llave propia de los documentos, que rota."
  }

  assert {
    condition     = aws_s3_bucket_versioning.this.versioning_configuration[0].status == "Enabled"
    error_message = "Un comprobante reemplazado por error debe poder recuperarse."
  }
}

run "solo_acepta_conexiones_cifradas" {
  command = apply

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.bucket.statement :
      sentencia.effect == "Deny" && anytrue([for condicion in sentencia.condition : condicion.variable == "aws:SecureTransport" && contains(condicion.values, "false")])
    ])
    error_message = "El bucket debe rechazar los pedidos sin TLS."
  }
}

run "la_credencial_del_proveedor_vive_en_secrets_manager_cifrada" {
  command = apply

  assert {
    condition     = aws_secretsmanager_secret.proveedor.name == "puriy-project-dev-proveedor-comprobantes" && aws_secretsmanager_secret.proveedor.kms_key_id == aws_kms_key.this.arn
    error_message = "La credencial del proveedor debe ir en su secreto del entorno, cifrada con la llave de los documentos."
  }
}

run "la_lambda_solo_escribe_bajo_las_ventas_y_lee_su_credencial" {
  command = apply

  assert {
    condition = alltrue([
      for sentencia in data.aws_iam_policy_document.emitir.statement :
      !contains(sentencia.resources, "*") && alltrue([for accion in sentencia.actions : !strcontains(accion, "*")])
    ])
    error_message = "Los permisos de la Lambda no deben usar comodines en recursos ni en acciones."
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.emitir.statement :
      contains(sentencia.actions, "s3:PutObject") && sentencia.resources == toset(["arn:aws:s3:::puriy-project-dev-documentos-123456789012/ventas/*"])
    ])
    error_message = "La Lambda solo debe escribir bajo ventas/."
  }

  assert {
    condition     = output.permisos_emitir_json != ""
    error_message = "El módulo debe dar la política de la Lambda para que el entorno se la pase."
  }
}

run "sin_proteccion_se_borra_todo_y_el_nombre_del_secreto_queda_libre" {
  command = apply

  variables {
    proteccion_borrado_habilitada = false
  }

  assert {
    condition     = aws_secretsmanager_secret.proveedor.recovery_window_in_days == 0 && aws_s3_bucket.this.force_destroy
    error_message = "Sin protección, el entorno se vuelve a crear seguido: el bucket debe borrarse con sus archivos y el nombre del secreto debe quedar libre."
  }
}

run "con_proteccion_el_secreto_se_puede_recuperar" {
  command = apply

  assert {
    condition     = aws_secretsmanager_secret.proveedor.recovery_window_in_days == 7 && !aws_s3_bucket.this.force_destroy
    error_message = "Con protección, el secreto borrado debe poder recuperarse por 7 días y el bucket con archivos no debe borrarse."
  }
}
