locals {
  nombre = "${var.proyecto}-${var.entorno}"
}

# Cada salida tiene su canal, salidas/<id>. El navegador escucha con su token de Cognito y solo
# publica quien firma con IAM, así nadie puede inventar que un asiento está libre u ocupado.
resource "aws_appsync_api" "this" {
  name = "${local.nombre}-tiempo-real"

  event_config {
    auth_provider {
      auth_type = "AWS_IAM"
    }

    auth_provider {
      auth_type = "AMAZON_COGNITO_USER_POOLS"

      cognito_config {
        aws_region   = var.region
        user_pool_id = var.user_pool_id
      }
    }

    # El grupo del personal entra como OpenID Connect, que es lo que Cognito es para quien recibe sus
    # tokens, porque el modo de Cognito ya es el de los pasajeros.
    auth_provider {
      auth_type = "OPENID_CONNECT"

      openid_connect_config {
        issuer = var.emisor_personal
      }
    }

    connection_auth_mode {
      auth_type = "AMAZON_COGNITO_USER_POOLS"
    }

    connection_auth_mode {
      auth_type = "OPENID_CONNECT"
    }

    default_publish_auth_mode {
      auth_type = "AWS_IAM"
    }

    default_subscribe_auth_mode {
      auth_type = "AMAZON_COGNITO_USER_POOLS"
    }

    default_subscribe_auth_mode {
      auth_type = "OPENID_CONNECT"
    }
  }

  tags = merge(
    { Name = "${local.nombre}-tiempo-real" },
    var.id_fijo == null ? {} : { _custom_id_ = var.id_fijo },
  )
}

resource "aws_appsync_channel_namespace" "salidas" {
  api_id = aws_appsync_api.this.api_id
  name   = "salidas"

  tags = {
    Name = "${local.nombre}-tiempo-real-salidas"
  }
}

data "aws_iam_policy_document" "publicar" {
  statement {
    sid       = "LeerSuCola"
    actions   = ["sqs:DeleteMessage", "sqs:GetQueueAttributes", "sqs:ReceiveMessage"]
    resources = [var.cola_arn]
  }

  statement {
    sid       = "PublicarEnLosCanalesDeLasSalidas"
    actions   = ["appsync:EventPublish"]
    resources = [aws_appsync_channel_namespace.salidas.channel_namespace_arn]
  }
}

resource "aws_lambda_event_source_mapping" "cola" {
  event_source_arn        = var.cola_arn
  function_name           = var.funcion_publicar_asientos
  batch_size              = 10
  function_response_types = ["ReportBatchItemFailures"]

  tags = {
    Name = "${local.nombre}-publicar-asientos"
  }
}
