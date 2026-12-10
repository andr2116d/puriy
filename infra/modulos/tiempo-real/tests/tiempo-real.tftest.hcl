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
