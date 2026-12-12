mock_provider "aws" {
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  # El provider revisa que estos atributos sean ARN de verdad.
  mock_resource "aws_appsync_api" {
    defaults = {
      dns = {
        HTTP     = "abc.appsync-api.sa-east-1.amazonaws.com"
        REALTIME = "abc.appsync-realtime-api.sa-east-1.amazonaws.com"
      }
    }
  }

  mock_resource "aws_appsync_channel_namespace" {
    defaults = {
      channel_namespace_arn = "arn:aws:appsync:sa-east-1:123456789012:apis/abc/channelNamespace/salidas"
    }
  }
}

variables {
  proyecto                  = "puriy-project"
  entorno                   = "dev"
  region                    = "sa-east-1"
  user_pool_id              = "sa-east-1_abc123"
  emisor_personal           = "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_def456"
  cola_arn                  = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-publicar-asientos.fifo"
  funcion_publicar_asientos = "arn:aws:lambda:sa-east-1:123456789012:function:puriy-project-dev-publicar-asientos"
}

run "se_lee_con_cognito_y_publica_solo_quien_tiene_permiso_de_iam" {
  command = plan

  assert {
    condition     = one(aws_appsync_api.this.event_config).default_subscribe_auth_mode[0].auth_type == "AMAZON_COGNITO_USER_POOLS"
    error_message = "Suscribirse a un canal debe pedir un token de Cognito."
  }

  assert {
    condition     = one(aws_appsync_api.this.event_config).default_publish_auth_mode[0].auth_type == "AWS_IAM"
    error_message = "Publicar debe pedir una firma de IAM, así ningún navegador puede publicar."
  }

  assert {
    condition     = aws_appsync_channel_namespace.salidas.name == "salidas"
    error_message = "Cada salida debe tener su canal bajo salidas."
  }
}

run "el_personal_escucha_el_mismo_mapa_que_los_pasajeros" {
  command = plan

  assert {
    condition = contains(flatten([
      for proveedor in one(aws_appsync_api.this.event_config).auth_provider :
      [for config in proveedor.openid_connect_config : config.issuer]
    ]), "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_def456")
    error_message = "La API de eventos debe aceptar los tokens del grupo del personal."
  }

  assert {
    condition = alltrue([
      for modos in [one(aws_appsync_api.this.event_config).connection_auth_mode, one(aws_appsync_api.this.event_config).default_subscribe_auth_mode] :
      toset([for modo in modos : modo.auth_type]) == toset(["AMAZON_COGNITO_USER_POOLS", "OPENID_CONNECT"])
    ])
    error_message = "Conectarse y escuchar debe valer para los pasajeros y para el personal."
  }

  assert {
    condition     = [for modo in one(aws_appsync_api.this.event_config).default_publish_auth_mode : modo.auth_type] == ["AWS_IAM"]
    error_message = "Aunque el personal escuche, publicar sigue siendo solo de la Lambda."
  }
}

run "la_lambda_solo_reintenta_los_mensajes_que_fallaron" {
  command = plan

  assert {
    condition     = contains(aws_lambda_event_source_mapping.cola.function_response_types, "ReportBatchItemFailures")
    error_message = "Un lote con un mensaje fallido no debe repetirse entero."
  }
}

run "los_permisos_no_usan_comodines" {
  command = apply

  assert {
    condition = alltrue([
      for sentencia in data.aws_iam_policy_document.publicar.statement :
      alltrue([for accion in sentencia.actions : !strcontains(accion, "*")]) && !contains(sentencia.resources, "*")
    ])
    error_message = "La Lambda debe tener acciones y recursos exactos."
  }
}
