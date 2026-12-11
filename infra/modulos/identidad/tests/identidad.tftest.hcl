mock_provider "aws" {
  # El provider revisa que el ID tenga la forma región_código.
  mock_resource "aws_cognito_user_pool" {
    defaults = {
      id       = "sa-east-1_Prueba123"
      endpoint = "cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Prueba123"
      arn      = "arn:aws:cognito-idp:sa-east-1:123456789012:userpool/sa-east-1_Prueba123"
    }
  }

  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }
}

variables {
  proyecto                      = "puriy-project"
  entorno                       = "dev"
  duracion_sesion_horas         = 12
  proteccion_borrado_habilitada = false
}

run "el_personal_entra_con_segundo_factor_y_solo_lo_crea_administracion" {
  command = plan

  assert {
    condition     = aws_cognito_user_pool.this["personal"].mfa_configuration == "ON"
    error_message = "El personal debe entrar siempre con segundo factor."
  }

  assert {
    condition     = aws_cognito_user_pool.this["personal"].software_token_mfa_configuration[0].enabled
    error_message = "El segundo factor del personal debe venir de una aplicación autenticadora."
  }

  assert {
    condition     = aws_cognito_user_pool.this["personal"].admin_create_user_config[0].allow_admin_create_user_only
    error_message = "Las cuentas del personal solo las debe crear administración."
  }
}

run "los_pasajeros_se_registran_solos_sin_segundo_factor" {
  command = plan

  assert {
    condition     = aws_cognito_user_pool.this["pasajeros"].mfa_configuration == "OFF"
    error_message = "Los pasajeros no deben necesitar segundo factor."
  }

  assert {
    condition     = !aws_cognito_user_pool.this["pasajeros"].admin_create_user_config[0].allow_admin_create_user_only
    error_message = "Los pasajeros deben poder crear su propia cuenta."
  }

  assert {
    condition     = length(aws_cognito_user_pool.this["pasajeros"].auto_verified_attributes) == 0
    error_message = "El correo de los pasajeros lo confirma la API con su código de 15 minutos; Cognito no debe mandar el suyo, que dura 24 horas."
  }

  assert {
    condition     = toset(aws_cognito_user_pool.this["personal"].auto_verified_attributes) == toset(["email"])
    error_message = "El correo del personal lo sigue confirmando Cognito."
  }
}

run "los_dos_grupos_entran_con_el_correo_y_recuperan_por_correo" {
  command = plan

  assert {
    condition = alltrue([
      for grupo in aws_cognito_user_pool.this :
      toset(grupo.username_attributes) == toset(["email"])
    ])
    error_message = "Todos deben iniciar sesión con su correo."
  }

  assert {
    condition = alltrue([
      for grupo in aws_cognito_user_pool.this :
      one(grupo.account_recovery_setting[0].recovery_mechanism[*].name) == "verified_email"
    ])
    error_message = "La contraseña olvidada solo debe recuperarse con un código al correo confirmado."
  }

  assert {
    condition = alltrue([
      for grupo in aws_cognito_user_pool.this :
      grupo.password_policy[0].minimum_length == 8 && grupo.password_policy[0].require_numbers
    ])
    error_message = "La contraseña debe tener al menos 8 caracteres y un número."
  }
}

run "los_errores_no_revelan_si_el_correo_existe" {
  command = plan

  assert {
    condition = alltrue([
      for cliente in aws_cognito_user_pool_client.this :
      cliente.prevent_user_existence_errors == "ENABLED"
    ])
    error_message = "Un correo desconocido y una contraseña mala deben responder igual."
  }
}

run "el_acceso_vence_a_los_60_minutos_y_la_sesion_se_puede_cerrar" {
  command = plan

  assert {
    condition = alltrue([
      for cliente in aws_cognito_user_pool_client.this :
      cliente.access_token_validity == 60 && cliente.id_token_validity == 60 &&
      cliente.token_validity_units[0].access_token == "minutes" && cliente.token_validity_units[0].id_token == "minutes"
    ])
    error_message = "El acceso debe vencer a los 60 minutos."
  }

  assert {
    condition = alltrue([
      for cliente in aws_cognito_user_pool_client.this :
      cliente.refresh_token_validity == var.duracion_sesion_horas && cliente.token_validity_units[0].refresh_token == "hours"
    ])
    error_message = "La sesión debe renovarse solo durante las horas que recibe el módulo."
  }

  assert {
    condition = alltrue([
      for cliente in aws_cognito_user_pool_client.this :
      cliente.enable_token_revocation
    ])
    error_message = "Cerrar sesión debe anular la renovación del acceso."
  }
}

run "la_web_entra_sin_secreto_y_solo_con_los_flujos_que_usa" {
  command = plan

  assert {
    condition = alltrue([
      for cliente in aws_cognito_user_pool_client.this :
      !cliente.generate_secret
    ])
    error_message = "La web no puede guardar un secreto, porque todo lo que llega al navegador es público."
  }

  assert {
    condition = alltrue([
      for cliente in aws_cognito_user_pool_client.this :
      toset(cliente.explicit_auth_flows) == toset(["ALLOW_USER_PASSWORD_AUTH", "ALLOW_REFRESH_TOKEN_AUTH"])
    ])
    error_message = "La web solo debe entrar con correo y contraseña y renovar su acceso."
  }
}

run "la_api_recibe_el_emisor_tal_como_viene_en_el_token" {
  command = apply

  assert {
    condition     = output.emisores["pasajeros"] == "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Prueba123"
    error_message = "El emisor debe llevar https://, igual que el campo iss del token; el endpoint de Cognito viene sin él."
  }

  assert {
    condition     = keys(output.emisores) == ["pasajeros", "personal"]
    error_message = "Debe haber un emisor para pasajeros y otro para el personal."
  }
}

run "cada_rol_del_personal_es_un_grupo" {
  command = apply

  assert {
    condition     = toset(keys(aws_cognito_user_group.personal)) == toset(["agente-ventas", "agente-embarque", "supervisor", "administracion"])
    error_message = "Cada rol del personal debe tener su grupo."
  }

  assert {
    condition     = alltrue([for grupo in aws_cognito_user_group.personal : grupo.user_pool_id == aws_cognito_user_pool.this["personal"].id])
    error_message = "Los roles deben estar en el grupo de usuarios del personal."
  }
}

run "prod_no_deja_borrar_las_cuentas" {
  command = plan

  variables {
    entorno                       = "prod"
    proteccion_borrado_habilitada = true
  }

  assert {
    condition = alltrue([
      for grupo in aws_cognito_user_pool.this :
      grupo.deletion_protection == "ACTIVE"
    ])
    error_message = "Con la protección activa no se deben poder borrar los grupos de usuarios."
  }

  assert {
    condition     = aws_cognito_user_pool.this["personal"].name == "puriy-project-prod-personal"
    error_message = "El nombre en AWS debe llevar el proyecto y el entorno."
  }
}

run "rechaza_un_entorno_desconocido" {
  command = plan

  variables {
    entorno = "pruebas"
  }

  expect_failures = [var.entorno]
}

run "rechaza_una_sesion_sin_duracion" {
  command = plan

  variables {
    duracion_sesion_horas = 0
  }

  expect_failures = [var.duracion_sesion_horas]
}

run "sin_ids_fijos_aws_elige_los_ids" {
  command = plan

  assert {
    condition = alltrue([
      for grupo in aws_cognito_user_pool.this : !contains(keys(grupo.tags), "_custom_id_")
    ])
    error_message = "Fuera de local, el ID del grupo de usuarios debe elegirlo AWS."
  }

  assert {
    condition     = aws_cognito_user_pool_client.this["personal"].name == "puriy-project-dev-personal-web"
    error_message = "Fuera de local, el cliente debe llevar su nombre normal."
  }
}

run "en_local_los_ids_son_fijos" {
  command = plan

  variables {
    entorno = "local"
    ids_fijos = {
      pasajeros = { user_pool = "sa-east-1_PasajerosLocal", cliente = "pasajeroslocal" }
      personal  = { user_pool = "sa-east-1_PersonalLocal", cliente = "personallocal" }
    }
  }

  assert {
    condition     = aws_cognito_user_pool.this["personal"].tags["_custom_id_"] == "sa-east-1_PersonalLocal"
    error_message = "En local, el grupo de usuarios debe pedir a LocalStack el ID fijo."
  }

  assert {
    condition     = aws_cognito_user_pool_client.this["pasajeros"].name == "_custom_id_:pasajeroslocal"
    error_message = "En local, el cliente debe pedir a LocalStack el ID fijo con su nombre."
  }
}

run "rechaza_ids_fijos_fuera_de_local" {
  command = plan

  variables {
    ids_fijos = {
      pasajeros = { user_pool = "sa-east-1_PasajerosLocal", cliente = "pasajeroslocal" }
    }
  }

  expect_failures = [var.ids_fijos]
}

run "rechaza_un_id_fijo_sin_region" {
  command = plan

  variables {
    entorno = "local"
    ids_fijos = {
      pasajeros = { user_pool = "PasajerosLocal", cliente = "pasajeroslocal" }
    }
  }

  expect_failures = [var.ids_fijos]
}

run "sin_correo_propio_cognito_manda_con_el_suyo" {
  command = plan

  assert {
    condition     = alltrue([for grupo in aws_cognito_user_pool.this : length(grupo.email_configuration) == 0 || grupo.email_configuration[0].email_sending_account == "COGNITO_DEFAULT"])
    error_message = "Sin identidad de SES, Cognito debe usar su propio correo."
  }
}

run "con_correo_propio_cognito_manda_desde_el_dominio" {
  command = plan

  variables {
    correo = {
      email_identity_arn = "arn:aws:ses:sa-east-1:123456789012:identity/dev.puriy.andr2116d.online"
      remitente          = "no-reply@dev.puriy.andr2116d.online"
    }
  }

  assert {
    condition = alltrue([
      for grupo in aws_cognito_user_pool.this :
      grupo.email_configuration[0].email_sending_account == "DEVELOPER" &&
      grupo.email_configuration[0].source_arn == "arn:aws:ses:sa-east-1:123456789012:identity/dev.puriy.andr2116d.online" &&
      grupo.email_configuration[0].from_email_address == "Puriy <no-reply@dev.puriy.andr2116d.online>"
    ])
    error_message = "Con identidad de SES, los dos grupos deben mandar sus correos como Puriy desde el dominio del entorno."
  }
}

run "al_confirmar_una_cuenta_se_llama_al_disparador" {
  command = plan

  variables {
    funcion_confirmacion_arn = "arn:aws:lambda:sa-east-1:123456789012:function:puriy-project-dev-confirmar-cuenta"
  }

  assert {
    condition     = aws_cognito_user_pool.this["pasajeros"].lambda_config[0].post_confirmation == "arn:aws:lambda:sa-east-1:123456789012:function:puriy-project-dev-confirmar-cuenta"
    error_message = "Confirmar una cuenta de pasajero debe llamar al disparador que crea su perfil."
  }

  assert {
    condition     = length(aws_cognito_user_pool.this["personal"].lambda_config) == 0
    error_message = "El personal no tiene perfil de pasajero, así que no debe llamar al disparador."
  }
}

run "la_api_solo_registra_y_confirma_pasajeros" {
  command = plan

  variables {
    rol_api_name = "puriy-project-dev-api-tarea"
  }

  assert {
    condition = alltrue([
      for sentencia in data.aws_iam_policy_document.registrar.statement :
      !contains(sentencia.resources, "*") && alltrue([for accion in sentencia.actions : !strcontains(accion, "*")])
    ])
    error_message = "El permiso para registrar pasajeros no debe tener comodines."
  }

  assert {
    condition     = toset(flatten(data.aws_iam_policy_document.registrar.statement[*].actions)) == toset(["cognito-idp:AdminConfirmSignUp", "cognito-idp:AdminDeleteUser", "cognito-idp:AdminGetUser", "cognito-idp:AdminUpdateUserAttributes"])
    error_message = "La API solo debe poder confirmar, consultar y limpiar las cuentas que registra."
  }

  assert {
    condition     = aws_iam_role_policy.registrar[0].role == "puriy-project-dev-api-tarea"
    error_message = "El permiso debe quedar en el rol de la tarea de la API."
  }
}

run "el_disparador_solo_sale_a_https_y_al_proxy" {
  command = plan

  variables {
    red                      = { vpc_id = "vpc-0123456789abcdef0" }
    proxy_grupo_seguridad_id = "sg-0123456789abcdef0"
  }

  assert {
    condition     = aws_vpc_security_group_egress_rule.confirmacion_https[0].from_port == 443 && aws_vpc_security_group_egress_rule.confirmacion_https[0].to_port == 443
    error_message = "El disparador solo debe salir por HTTPS a KMS."
  }

  assert {
    condition     = aws_vpc_security_group_egress_rule.confirmacion_proxy[0].referenced_security_group_id == "sg-0123456789abcdef0" && aws_vpc_security_group_egress_rule.confirmacion_proxy[0].from_port == 5432
    error_message = "El disparador solo debe entrar a PostgreSQL por el RDS Proxy."
  }
}

run "el_disparador_solo_descifra_con_la_llave_de_los_datos" {
  command = plan

  variables {
    llave_datos_arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
  }

  assert {
    condition     = toset(flatten(data.aws_iam_policy_document.confirmacion.statement[*].actions)) == toset(["kms:Decrypt"])
    error_message = "El disparador solo debe descifrar el documento; nunca cifrar ni calcular huellas."
  }

  assert {
    condition     = toset(flatten(data.aws_iam_policy_document.confirmacion.statement[*].resources)) == toset(["arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"])
    error_message = "El disparador solo debe usar la llave de los datos personales."
  }
}
