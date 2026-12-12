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

run "los_boletos_se_firman_con_una_llave_asimetrica_propia" {
  command = apply

  assert {
    condition     = aws_kms_key.firma.customer_master_key_spec == "ECC_NIST_P256" && aws_kms_key.firma.key_usage == "SIGN_VERIFY"
    error_message = "Los QR de los boletos se firman con una llave de curva elíptica que solo firma y verifica: es corta y no sirve para cifrar."
  }

  assert {
    condition     = aws_kms_alias.firma.name == "alias/puriy-project-dev-documentos-firma" && output.llave_firma_alias == aws_kms_alias.firma.name
    error_message = "La llave de firma debe tener su alias, que reciben la Lambda que firma y la API que verifica."
  }
}

run "la_lambda_del_boleto_solo_escribe_boletos_y_firma" {
  command = apply

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.generar_boleto.statement :
      sentencia.actions == toset(["s3:PutObject"]) && sentencia.resources == toset(["arn:aws:s3:::puriy-project-dev-documentos-123456789012/boletos/*"])
    ])
    error_message = "La Lambda solo debe escribir bajo boletos/, no los comprobantes."
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.generar_boleto.statement :
      sentencia.actions == toset(["kms:Sign"]) && sentencia.resources == toset([aws_kms_key.firma.arn])
    ])
    error_message = "La Lambda debe poder firmar solo con la llave de los boletos."
  }

  assert {
    condition = !anytrue([
      for sentencia in data.aws_iam_policy_document.generar_boleto.statement :
      contains(sentencia.actions, "secretsmanager:GetSecretValue") || contains(sentencia.actions, "kms:Verify")
    ])
    error_message = "La Lambda del boleto no lee la credencial del proveedor ni verifica: solo firma."
  }

  assert {
    condition     = output.permisos_generar_boleto_json == data.aws_iam_policy_document.generar_boleto.json
    error_message = "El módulo debe entregar la política de la Lambda que genera los boletos."
  }
}

run "la_lambda_del_boleto_descifra_los_datos_de_los_pasajeros" {
  command = apply

  variables {
    llave_datos_arn = "arn:aws:kms:sa-east-1:123456789012:key/11111111-1111-1111-1111-111111111111"
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.generar_boleto.statement :
      sentencia.actions == toset(["kms:Decrypt"]) && sentencia.resources == toset([var.llave_datos_arn])
    ])
    error_message = "El boleto lleva el nombre y el documento del pasajero, que se guardan cifrados."
  }
}

run "la_api_solo_verifica_las_firmas" {
  command = apply

  variables {
    rol_api_arn = "arn:aws:iam::123456789012:role/puriy-project-dev-api-tarea"
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.llave_firma.statement :
      sentencia.actions == toset(["kms:Verify"]) && anytrue([for p in sentencia.principals : p.identifiers == toset([var.rol_api_arn])])
    ])
    error_message = "La API debe poder verificar la firma de un QR al embarcar, y nada más con esa llave."
  }
}

run "sin_la_api_nadie_mas_verifica" {
  command = apply

  assert {
    condition = !anytrue([
      for sentencia in data.aws_iam_policy_document.llave_firma.statement : contains(sentencia.actions, "kms:Verify")
    ])
    error_message = "Sin la API, como en local, la llave no le da a nadie más el permiso de verificar."
  }
}

run "la_lambda_del_manifiesto_solo_escribe_bajo_salidas_y_descifra_los_datos" {
  command = apply

  variables {
    llave_datos_arn = "arn:aws:kms:sa-east-1:123456789012:key/11111111-1111-1111-1111-111111111111"
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.generar_manifiesto.statement :
      sentencia.actions == toset(["s3:PutObject"]) && sentencia.resources == toset(["arn:aws:s3:::puriy-project-dev-documentos-123456789012/salidas/*"])
    ])
    error_message = "La Lambda solo debe escribir bajo salidas/, no los comprobantes ni los boletos."
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.generar_manifiesto.statement :
      sentencia.actions == toset(["kms:Decrypt"]) && sentencia.resources == toset([var.llave_datos_arn])
    ])
    error_message = "El manifiesto lleva el nombre y el documento de cada pasajero, que se guardan cifrados."
  }

  assert {
    condition = !anytrue([
      for sentencia in data.aws_iam_policy_document.generar_manifiesto.statement :
      contains(sentencia.actions, "kms:Sign") || contains(sentencia.actions, "secretsmanager:GetSecretValue")
    ])
    error_message = "El manifiesto no firma ni lee la credencial del proveedor."
  }

  assert {
    condition     = output.permisos_generar_manifiesto_json == data.aws_iam_policy_document.generar_manifiesto.json
    error_message = "El módulo debe entregar la política de la Lambda que genera el manifiesto."
  }
}
run "el_correo_solo_lee_los_boletos_y_los_comprobantes" {
  command = apply

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.leer_para_correo.statement :
      sentencia.actions == toset(["s3:GetObject"]) && sentencia.resources == toset([
        "arn:aws:s3:::puriy-project-dev-documentos-123456789012/boletos/*",
        "arn:aws:s3:::puriy-project-dev-documentos-123456789012/ventas/*",
      ])
    ])
    error_message = "El correo solo debe leer los boletos y los archivos de cada venta, no los manifiestos."
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.leer_para_correo.statement :
      sentencia.actions == toset(["kms:Decrypt"]) && sentencia.resources == toset([aws_kms_key.this.arn]) && anytrue([for c in sentencia.condition : c.variable == "kms:ViaService"])
    ])
    error_message = "El correo debe poder descifrar los archivos solo a través de S3."
  }

  assert {
    condition = !anytrue([
      for sentencia in data.aws_iam_policy_document.leer_para_correo.statement :
      contains(sentencia.actions, "s3:PutObject") || contains(sentencia.actions, "kms:GenerateDataKey")
    ])
    error_message = "El correo no escribe ni cambia ningún documento."
  }

  assert {
    condition     = output.permisos_leer_para_correo_json == data.aws_iam_policy_document.leer_para_correo.json
    error_message = "El módulo debe entregar la política de lectura del correo."
  }
}

run "la_api_solo_lee_los_boletos_y_los_pdf_de_los_comprobantes" {
  command = apply

  variables {
    rol_api_arn = "arn:aws:iam::123456789012:role/puriy-project-dev-api-tarea"
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.bucket.statement :
      sentencia.actions == toset(["s3:GetObject"]) &&
      sentencia.resources == toset(["${aws_s3_bucket.this.arn}/boletos/*", "${aws_s3_bucket.this.arn}/ventas/*.pdf"]) &&
      anytrue([for p in sentencia.principals : p.identifiers == toset([var.rol_api_arn])])
    ])
    error_message = "La API debe firmar enlaces solo para los boletos y los PDF de los comprobantes, no para sus XML ni la constancia."
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.llave.statement :
      sentencia.actions == toset(["kms:Decrypt"]) &&
      anytrue([for p in sentencia.principals : p.identifiers == toset([var.rol_api_arn])]) &&
      anytrue([for c in sentencia.condition : c.variable == "kms:ViaService" && contains(c.values, "s3.sa-east-1.amazonaws.com")])
    ])
    error_message = "La API debe descifrar los documentos solo a través de S3, cuando alguien baja un archivo con su enlace."
  }
}

run "sin_la_api_nadie_lee_los_documentos" {
  command = apply

  assert {
    condition = !anytrue([
      for sentencia in data.aws_iam_policy_document.bucket.statement : contains(sentencia.actions, "s3:GetObject")
    ])
    error_message = "Sin la API, como en local, la política del bucket no le da a nadie permiso de leer."
  }
}
