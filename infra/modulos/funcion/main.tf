locals {
  nombre     = "${var.proyecto}-${var.entorno}-${var.nombre}"
  grupo_logs = "/${var.proyecto}/${var.entorno}/funciones/${var.nombre}"
}

data "aws_caller_identity" "this" {}

data "aws_region" "this" {}

resource "aws_cloudwatch_log_group" "this" {
  #checkov:skip=CKV_AWS_338:cada entorno elige la retención: prod guarda un año, y dev y qa menos porque solo registran pruebas
  name              = local.grupo_logs
  retention_in_days = var.retencion_logs_dias
  kms_key_id        = aws_kms_key.this.arn

  tags = {
    Name = local.nombre
  }
}

resource "aws_sqs_queue" "errores" {
  name                      = "${local.nombre}-errores"
  message_retention_seconds = 1209600
  kms_master_key_id         = aws_kms_key.this.arn

  tags = {
    Name = "${local.nombre}-errores"
  }
}

resource "aws_lambda_function" "this" {
  #checkov:skip=CKV_AWS_272:el zip lo compila y sube solo el pipeline al bucket de artefactos, que nadie más puede escribir
  #checkov:skip=CKV_AWS_115:la cuenta tiene un límite bajo de ejecuciones a la vez, y reservar cupo para una función se lo quita a las demás
  #checkov:skip=CKV_AWS_117:las funciones que no usan la base no entran a la VPC; así no pagan endpoints privados para llegar a S3
  function_name = local.nombre
  description   = var.descripcion
  role          = aws_iam_role.this.arn
  runtime       = "provided.al2023"
  handler       = "bootstrap"
  architectures = ["arm64"]
  s3_bucket     = var.codigo_bucket
  s3_key        = var.codigo_clave
  memory_size   = var.memoria_mb
  timeout       = var.tiempo_limite_segundos
  kms_key_arn   = aws_kms_key.this.arn

  dynamic "environment" {
    for_each = length(var.variables_entorno) > 0 ? [var.variables_entorno] : []

    content {
      variables = environment.value
    }
  }

  dead_letter_config {
    target_arn = aws_sqs_queue.errores.arn
  }

  tracing_config {
    mode = "Active"
  }

  logging_config {
    log_format = "JSON"
    log_group  = aws_cloudwatch_log_group.this.name
  }

  tags = {
    Name = local.nombre
  }

  depends_on = [aws_iam_role_policy.this]
}
