locals {
  # El personal va en su propio grupo de usuarios porque Cognito exige el segundo factor a todo un
  # grupo o a nadie, y a los pasajeros no se les pide.
  grupos_usuarios = {
    # El correo del pasajero lo confirma la API con un código que vence a los 15 minutos; el de
    # Cognito dura 24 horas y no se puede acortar.
    pasajeros = {
      segundo_factor      = "OFF"
      solo_administracion = false
      cognito_verifica    = false
    }
    personal = {
      segundo_factor      = "ON"
      solo_administracion = true
      cognito_verifica    = true
    }
  }

  roles_personal = toset(["agente-ventas", "agente-embarque", "supervisor", "administracion"])
}

resource "aws_cognito_user_pool" "this" {
  for_each = local.grupos_usuarios

  name                     = "${var.proyecto}-${var.entorno}-${each.key}"
  username_attributes      = ["email"]
  auto_verified_attributes = each.value.cognito_verifica ? ["email"] : []
  mfa_configuration        = each.value.segundo_factor
  deletion_protection      = var.proteccion_borrado_habilitada ? "ACTIVE" : "INACTIVE"

  username_configuration {
    case_sensitive = false
  }

  password_policy {
    minimum_length                   = 8
    require_numbers                  = true
    require_lowercase                = false
    require_uppercase                = false
    require_symbols                  = false
    temporary_password_validity_days = 3
  }

  account_recovery_setting {
    recovery_mechanism {
      name     = "verified_email"
      priority = 1
    }
  }

  admin_create_user_config {
    allow_admin_create_user_only = each.value.solo_administracion
  }

  dynamic "email_configuration" {
    for_each = var.correo == null ? [] : [var.correo]

    content {
      email_sending_account = "DEVELOPER"
      source_arn            = email_configuration.value.email_identity_arn
      from_email_address    = "Puriy <${email_configuration.value.remitente}>"
    }
  }

  dynamic "lambda_config" {
    for_each = each.key == "pasajeros" && var.funcion_confirmacion_arn != null ? [var.funcion_confirmacion_arn] : []

    content {
      post_confirmation = lambda_config.value
    }
  }

  dynamic "software_token_mfa_configuration" {
    for_each = each.value.segundo_factor == "ON" ? [true] : []

    content {
      enabled = true
    }
  }

  tags = merge(
    { Name = "${var.proyecto}-${var.entorno}-${each.key}" },
    contains(keys(var.ids_fijos), each.key) ? { _custom_id_ = var.ids_fijos[each.key].user_pool } : {},
  )
}

resource "aws_cognito_user_pool_client" "this" {
  for_each = local.grupos_usuarios

  name                          = contains(keys(var.ids_fijos), each.key) ? "_custom_id_:${var.ids_fijos[each.key].cliente}" : "${var.proyecto}-${var.entorno}-${each.key}-web"
  user_pool_id                  = aws_cognito_user_pool.this[each.key].id
  generate_secret               = false
  prevent_user_existence_errors = "ENABLED"
  enable_token_revocation       = true
  explicit_auth_flows           = ["ALLOW_USER_PASSWORD_AUTH", "ALLOW_REFRESH_TOKEN_AUTH"]
  access_token_validity         = 60
  id_token_validity             = 60
  refresh_token_validity        = var.duracion_sesion_horas

  token_validity_units {
    access_token  = "minutes"
    id_token      = "minutes"
    refresh_token = "hours"
  }
}

resource "aws_cognito_user_group" "personal" {
  for_each = local.roles_personal

  name         = each.key
  user_pool_id = aws_cognito_user_pool.this["personal"].id
}

# La API registra a cada pasajero con SignUp, que no pide permiso, y lo confirma cuando escribe su
# código. Si el registro queda a medias, borra la cuenta sin confirmar para que la persona lo intente
# de nuevo.
data "aws_iam_policy_document" "registrar" {
  statement {
    sid = "ConfirmarPasajeros"
    actions = [
      "cognito-idp:AdminConfirmSignUp",
      "cognito-idp:AdminDeleteUser",
      "cognito-idp:AdminGetUser",
      "cognito-idp:AdminUpdateUserAttributes",
    ]
    resources = [aws_cognito_user_pool.this["pasajeros"].arn]
  }
}

resource "aws_iam_role_policy" "registrar" {
  count = var.rol_api_name == null ? 0 : 1

  name   = "registrar-pasajeros"
  role   = var.rol_api_name
  policy = data.aws_iam_policy_document.registrar.json
}

# El disparador descifra el documento del registro para avisar con él que la cuenta se confirmó.
data "aws_iam_policy_document" "confirmacion" {
  statement {
    sid       = "DescifrarElRegistro"
    actions   = ["kms:Decrypt"]
    resources = var.llave_datos_arn == null ? [] : [var.llave_datos_arn]
  }
}
