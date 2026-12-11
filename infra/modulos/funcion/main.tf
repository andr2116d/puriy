locals {
  nombre = "${var.proyecto}-${var.entorno}-${var.nombre}"
  # La base va después de las variables propias, así ninguna de ellas la cambia. La contraseña solo
  # existe en local: en AWS se entra con un token de IAM.
  base_datos = var.base_datos == null ? {} : merge({
    BASE_DATOS_HOST    = var.base_datos.host
    BASE_DATOS_NOMBRE  = var.base_datos.nombre
    BASE_DATOS_USUARIO = var.base_datos.usuario
    BASE_DATOS_TLS     = var.base_datos.contrasena == "" ? "true" : "false"
  }, var.base_datos.contrasena == "" ? {} : { BASE_DATOS_CONTRASENA = var.base_datos.contrasena })
  variables_entorno = merge(var.variables_entorno, local.base_datos)
}

data "aws_caller_identity" "this" {}

data "aws_region" "this" {}

data "aws_iam_policy_document" "confianza" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }
  }
}

resource "aws_iam_role" "this" {
  name               = local.nombre
  description        = "Lo asume la Lambda ${local.nombre}."
  assume_role_policy = data.aws_iam_policy_document.confianza.json

  tags = {
    Name = local.nombre
  }
}

resource "aws_iam_role_policy" "permisos" {
  count = var.permisos_json == null ? 0 : 1

  name   = "permisos-propios"
  role   = aws_iam_role.this.id
  policy = var.permisos_json
}

data "aws_iam_policy_document" "base_datos" {
  statement {
    sid       = "EntrarALaBase"
    actions   = ["rds-db:connect"]
    resources = ["arn:aws:rds-db:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:dbuser:${try(var.base_datos.resource_id, "")}/${try(var.base_datos.usuario, "")}"]
  }
}

resource "aws_iam_role_policy" "base_datos" {
  count = var.base_datos == null ? 0 : 1

  name   = "entrar-a-la-base"
  role   = aws_iam_role.this.id
  policy = data.aws_iam_policy_document.base_datos.json
}

#trivy:ignore:AWS-0017 los logs no llevan datos personales ni secretos y CloudWatch ya los cifra; una llave por función no agrega protección
resource "aws_cloudwatch_log_group" "this" {
  #checkov:skip=CKV_AWS_158:los logs no llevan datos personales ni secretos y CloudWatch ya los cifra; una llave por función no agrega protección
  #checkov:skip=CKV_AWS_338:cada entorno elige la retención: prod guarda un año, y dev y qa menos porque solo registran pruebas
  name              = "/${var.proyecto}/${var.entorno}/lambda/${var.nombre}"
  retention_in_days = var.retencion_logs_dias

  tags = {
    Name = local.nombre
  }
}

data "aws_iam_policy_document" "logs" {
  statement {
    sid       = "EscribirSusLogs"
    actions   = ["logs:CreateLogStream", "logs:PutLogEvents"]
    resources = ["${aws_cloudwatch_log_group.this.arn}:*"]
  }

  statement {
    sid       = "MandarSusTrazas"
    actions   = ["xray:PutTelemetryRecords", "xray:PutTraceSegments"]
    resources = ["*"]
  }

  statement {
    sid       = "GuardarLoQueFalla"
    actions   = ["sqs:SendMessage"]
    resources = [aws_sqs_queue.errores.arn]
  }
}

resource "aws_iam_role_policy" "logs" {
  name   = "logs-trazas-y-errores"
  role   = aws_iam_role.this.id
  policy = data.aws_iam_policy_document.logs.json
}

# Lambda reintenta dos veces una invocación asíncrona que falla; después la deja en esta cola por
# 14 días para revisarla o volver a procesarla.
resource "aws_sqs_queue" "errores" {
  name                      = "${local.nombre}-errores"
  message_retention_seconds = 1209600
  sqs_managed_sse_enabled   = true

  tags = {
    Name = "${local.nombre}-errores"
  }
}

data "aws_iam_policy_document" "red" {
  #checkov:skip=CKV_AWS_356:Lambda crea y borra su interfaz de red con IDs que todavía no existen, por eso AWS la documenta sobre *
  #checkov:skip=CKV_AWS_111:Lambda crea y borra su interfaz de red con IDs que todavía no existen, por eso AWS la documenta sobre *
  statement {
    sid       = "CrearSuInterfazDeRed"
    actions   = ["ec2:AssignPrivateIpAddresses", "ec2:CreateNetworkInterface", "ec2:DeleteNetworkInterface", "ec2:DescribeNetworkInterfaces", "ec2:UnassignPrivateIpAddresses"]
    resources = ["*"]
  }
}

resource "aws_iam_role_policy" "red" {
  #checkov:skip=CKV_AWS_290:Lambda crea y borra su interfaz de red con IDs que todavía no existen, por eso AWS la documenta sobre *
  #checkov:skip=CKV_AWS_355:Lambda crea y borra su interfaz de red con IDs que todavía no existen, por eso AWS la documenta sobre *
  count = var.red == null ? 0 : 1

  name   = "interfaz-de-red"
  role   = aws_iam_role.this.id
  policy = data.aws_iam_policy_document.red.json
}

resource "aws_lambda_function" "this" {
  #checkov:skip=CKV_AWS_272:el código solo lo sube el pipeline, que construye cada zip desde el repo revisado
  #checkov:skip=CKV_AWS_173:las variables de entorno no llevan secretos; esos se leen de Secrets Manager
  #checkov:skip=CKV_AWS_117:cada Lambda decide si entra a la VPC; solo lo hace la que llega a la base
  function_name                  = local.nombre
  description                    = var.descripcion
  role                           = aws_iam_role.this.arn
  runtime                        = "provided.al2023"
  handler                        = "bootstrap"
  architectures                  = ["arm64"]
  s3_bucket                      = var.codigo.bucket
  s3_key                         = var.codigo.clave
  memory_size                    = var.memoria_mb
  timeout                        = var.tiempo_limite_segundos
  reserved_concurrent_executions = var.concurrencia_maxima

  dynamic "environment" {
    for_each = length(local.variables_entorno) > 0 ? [true] : []

    content {
      variables = local.variables_entorno
    }
  }

  dynamic "vpc_config" {
    for_each = var.red == null ? [] : [var.red]

    content {
      subnet_ids         = vpc_config.value.subred_ids
      security_group_ids = [vpc_config.value.grupo_seguridad_id]
    }
  }

  logging_config {
    log_format = "JSON"
    log_group  = aws_cloudwatch_log_group.this.name
  }

  tracing_config {
    mode = "Active"
  }

  dead_letter_config {
    target_arn = aws_sqs_queue.errores.arn
  }

  tags = {
    Name = local.nombre
  }

  # Los permisos propios van antes, porque quien lea la salida de la función puede conectarla de
  # inmediato a una cola, y AWS revisa que el rol ya pueda leerla.
  depends_on = [aws_iam_role_policy.logs, aws_iam_role_policy.red, aws_iam_role_policy.permisos, aws_iam_role_policy.base_datos]
}

resource "aws_lambda_permission" "invocador" {
  for_each = var.invocadores

  statement_id   = each.key
  action         = "lambda:InvokeFunction"
  function_name  = aws_lambda_function.this.function_name
  principal      = each.value.servicio
  source_arn     = each.value.origen_arn
  source_account = data.aws_caller_identity.this.account_id
}
