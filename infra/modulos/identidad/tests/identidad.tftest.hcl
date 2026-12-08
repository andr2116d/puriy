mock_provider "aws" {
  # El provider revisa que el ID tenga la forma región_código.
  mock_resource "aws_cognito_user_pool" {
    defaults = {
      id       = "sa-east-1_Prueba123"
      endpoint = "cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Prueba123"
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
    condition     = toset(aws_cognito_user_pool.this["pasajeros"].auto_verified_attributes) == toset(["email"])
    error_message = "El correo de los pasajeros debe confirmarse con un código."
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
