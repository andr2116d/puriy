locals {
  nombre = "${var.proyecto}-${var.entorno}"
  # La Lambda que atiende los avisos puede tardar hasta 30 segundos; AWS pide que el aviso quede
  # oculto al menos seis veces eso mientras se atiende.
  segundos_por_aviso = 30
}

data "aws_caller_identity" "this" {}

data "aws_region" "this" {}

# Un aviso que falla cinco veces espera aquí 14 días para revisarlo, con una alarma.
resource "aws_sqs_queue" "errores" {
  name                      = "${local.nombre}-avisos-pago-errores.fifo"
  fifo_queue                = true
  message_retention_seconds = 1209600
  sqs_managed_sse_enabled   = true

  tags = {
    Name = "${local.nombre}-avisos-pago-errores"
  }
}

# Los avisos de una misma compra comparten grupo, así se atienden en orden. El mismo aviso mandado
# dos veces en 5 minutos se guarda una sola vez.
resource "aws_sqs_queue" "avisos" {
  name                       = "${local.nombre}-avisos-pago.fifo"
  fifo_queue                 = true
  deduplication_scope        = "messageGroup"
  fifo_throughput_limit      = "perMessageGroupId"
  visibility_timeout_seconds = 6 * local.segundos_por_aviso
  message_retention_seconds  = 345600
  sqs_managed_sse_enabled    = true
  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.errores.arn
    maxReceiveCount     = 5
  })

  tags = {
    Name = "${local.nombre}-avisos-pago"
  }
}

resource "aws_sqs_queue_redrive_allow_policy" "errores" {
  queue_url = aws_sqs_queue.errores.id
  redrive_allow_policy = jsonencode({
    redrivePermission = "byQueue"
    sourceQueueArns   = [aws_sqs_queue.avisos.arn]
  })
}

resource "aws_api_gateway_rest_api" "this" {
  name        = "${local.nombre}-avisos-pago"
  description = "Recibe los avisos de la pasarela de pagos de ${local.nombre} y los deja en su cola."

  endpoint_configuration {
    types = ["REGIONAL"]
  }

  tags = {
    Name = "${local.nombre}-avisos-pago"
  }

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_api_gateway_resource" "avisos" {
  rest_api_id = aws_api_gateway_rest_api.this.id
  parent_id   = aws_api_gateway_rest_api.this.root_resource_id
  path_part   = "avisos"
}

# La pasarela no firma sus avisos con IAM. Igual nadie puede confirmar un pago con un aviso falso:
# antes de creerle, la Lambda consulta el cobro a la pasarela.
resource "aws_api_gateway_method" "aviso" {
  #checkov:skip=CKV_AWS_59:la pasarela no firma con IAM; un aviso nunca se cree sin consultar el cobro a la pasarela
  #checkov:skip=CKV2_AWS_53:la API no lee el cuerpo, solo pasa a la cola el aviso y el pago, que la Lambda valida
  rest_api_id   = aws_api_gateway_rest_api.this.id
  resource_id   = aws_api_gateway_resource.avisos.id
  http_method   = "POST"
  authorization = "NONE"
}

# Solo pasan a la cola el ID del aviso y el del pago: el resto del aviso puede traer datos de la
# persona, como su correo, y la Lambda no los necesita porque consulta el cobro a la pasarela.
resource "aws_api_gateway_integration" "aviso" {
  rest_api_id             = aws_api_gateway_rest_api.this.id
  resource_id             = aws_api_gateway_resource.avisos.id
  http_method             = aws_api_gateway_method.aviso.http_method
  type                    = "AWS"
  integration_http_method = "POST"
  uri                     = "arn:aws:apigateway:${data.aws_region.this.region}:sqs:path/${data.aws_caller_identity.this.account_id}/${aws_sqs_queue.avisos.name}"
  credentials             = aws_iam_role.api.arn
  passthrough_behavior    = "NEVER"

  request_parameters = {
    "integration.request.header.Content-Type" = "'application/x-www-form-urlencoded'"
  }

  request_templates = {
    "application/json" = <<-VTL
      #set($aviso = $util.escapeJavaScript($input.path('$.id')))
      #set($pago = $util.escapeJavaScript($input.path('$.data.metadata.pago_id')))
      #set($compra = $util.escapeJavaScript($input.path('$.data.metadata.compra_id')))
      Action=SendMessage&MessageGroupId=$util.urlEncode($compra)&MessageDeduplicationId=$util.urlEncode($aviso)&MessageBody=$util.urlEncode("{""aviso"":""$aviso"",""pago"":""$pago""}")
    VTL
  }
}

resource "aws_api_gateway_method_response" "recibido" {
  rest_api_id = aws_api_gateway_rest_api.this.id
  resource_id = aws_api_gateway_resource.avisos.id
  http_method = aws_api_gateway_method.aviso.http_method
  status_code = "200"
}

resource "aws_api_gateway_method_response" "invalido" {
  rest_api_id = aws_api_gateway_rest_api.this.id
  resource_id = aws_api_gateway_resource.avisos.id
  http_method = aws_api_gateway_method.aviso.http_method
  status_code = "400"
}

resource "aws_api_gateway_integration_response" "recibido" {
  rest_api_id = aws_api_gateway_rest_api.this.id
  resource_id = aws_api_gateway_resource.avisos.id
  http_method = aws_api_gateway_method.aviso.http_method
  status_code = aws_api_gateway_method_response.recibido.status_code

  response_templates = {
    "application/json" = jsonencode({ recibido = true })
  }

  depends_on = [aws_api_gateway_integration.aviso]
}

# SQS rechaza un aviso sin compra o sin ID; la pasarela recibe 400 y no lo repite.
resource "aws_api_gateway_integration_response" "invalido" {
  rest_api_id       = aws_api_gateway_rest_api.this.id
  resource_id       = aws_api_gateway_resource.avisos.id
  http_method       = aws_api_gateway_method.aviso.http_method
  status_code       = aws_api_gateway_method_response.invalido.status_code
  selection_pattern = "4\\d{2}"

  response_templates = {
    "application/json" = jsonencode({ error = "El aviso no tiene la forma esperada." })
  }

  depends_on = [aws_api_gateway_integration.aviso]
}

resource "aws_api_gateway_deployment" "this" {
  rest_api_id = aws_api_gateway_rest_api.this.id

  # Un cambio en la API solo se publica con un despliegue nuevo.
  triggers = {
    version = sha1(jsonencode([
      aws_api_gateway_resource.avisos,
      aws_api_gateway_method.aviso,
      aws_api_gateway_integration.aviso,
      aws_api_gateway_integration_response.recibido,
      aws_api_gateway_integration_response.invalido,
    ]))
  }

  lifecycle {
    create_before_destroy = true
  }
}

#trivy:ignore:AWS-0017 los logs de acceso no llevan el cuerpo del aviso ni datos de personas, y CloudWatch ya los cifra
resource "aws_cloudwatch_log_group" "api" {
  #checkov:skip=CKV_AWS_158:los logs de acceso no llevan el cuerpo del aviso ni datos de personas, y CloudWatch ya los cifra
  #checkov:skip=CKV_AWS_338:cada entorno elige la retención: prod guarda un año, y dev y qa menos porque solo registran pruebas
  name              = "/${var.proyecto}/${var.entorno}/avisos-pago/api"
  retention_in_days = var.retencion_logs_dias

  tags = {
    Name = "${local.nombre}-avisos-pago-api"
  }
}

resource "aws_api_gateway_stage" "this" {
  #checkov:skip=CKV_AWS_120:cada aviso es distinto y debe llegar a la cola; guardarlo en caché lo perdería
  #checkov:skip=CKV2_AWS_51:la pasarela no presenta un certificado de cliente; el aviso se verifica consultando el cobro
  #checkov:skip=CKV2_AWS_29:el WAF regional se asocia aparte y solo fuera de local, donde LocalStack no lo aplica
  #checkov:skip=CKV2_AWS_77:el WAF regional del módulo proteccion lleva AWSManagedRulesKnownBadInputsRuleSet, que cubre Log4j
  rest_api_id          = aws_api_gateway_rest_api.this.id
  deployment_id        = aws_api_gateway_deployment.this.id
  stage_name           = "v1"
  xray_tracing_enabled = true

  access_log_settings {
    destination_arn = aws_cloudwatch_log_group.api.arn
    format = jsonencode({
      pedido   = "$context.requestId"
      ip       = "$context.identity.sourceIp"
      hora     = "$context.requestTime"
      metodo   = "$context.httpMethod"
      ruta     = "$context.resourcePath"
      estado   = "$context.status"
      error    = "$context.integrationErrorMessage"
      waf      = "$context.waf.status"
      duracion = "$context.responseLatency"
    })
  }

  tags = {
    Name = "${local.nombre}-avisos-pago"
  }
}

resource "aws_api_gateway_method_settings" "this" {
  #checkov:skip=CKV_AWS_225:cada aviso es distinto y debe llegar a la cola; guardarlo en caché lo perdería
  rest_api_id = aws_api_gateway_rest_api.this.id
  stage_name  = aws_api_gateway_stage.this.stage_name
  method_path = "*/*"

  settings {
    metrics_enabled        = true
    logging_level          = "ERROR"
    data_trace_enabled     = false
    throttling_rate_limit  = var.avisos_por_segundo
    throttling_burst_limit = 2 * var.avisos_por_segundo
  }
}

resource "aws_wafv2_web_acl_association" "this" {
  count = var.waf == null ? 0 : 1

  resource_arn = aws_api_gateway_stage.this.arn
  web_acl_arn  = var.waf.web_acl_arn
}
