resource "aws_default_security_group" "this" {
  vpc_id  = aws_vpc.this.id
  ingress = []
  egress  = []

  tags = {
    Name = "${local.nombre}-por-defecto"
  }
}

# Aunque la capa de datos ya no tiene rutas hacia afuera, esta lista frena cualquier tráfico que no
# venga de la propia VPC si algún día se agrega una ruta por error.
resource "aws_network_acl" "datos" {
  vpc_id     = aws_vpc.this.id
  subnet_ids = [for subred in aws_subnet.datos : subred.id]

  tags = {
    Name = "${local.nombre}-datos"
  }
}

resource "aws_network_acl_rule" "datos_entrada" {
  for_each = { for indice, puerto in var.puertos_datos : tostring(puerto) => indice }

  network_acl_id = aws_network_acl.datos.id
  egress         = false
  rule_number    = 100 + each.value
  rule_action    = "allow"
  protocol       = "tcp"
  from_port      = tonumber(each.key)
  to_port        = tonumber(each.key)
  cidr_block     = var.cidr
}

# Las respuestas vuelven por un puerto alto que elige quien abrió la conexión.
resource "aws_network_acl_rule" "datos_salida" {
  network_acl_id = aws_network_acl.datos.id
  egress         = true
  rule_number    = 100
  rule_action    = "allow"
  protocol       = "tcp"
  from_port      = 1024
  to_port        = 65535
  cidr_block     = var.cidr
}

data "aws_iam_policy_document" "llave" {
  #checkov:skip=CKV_AWS_109:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_111:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso
  #checkov:skip=CKV_AWS_356:en una política de llave el recurso * es la propia llave, y la cuenta necesita control total para no quedarse sin acceso

  statement {
    sid       = "CuentaAdministraLaLlave"
    actions   = ["kms:*"]
    resources = ["*"]

    principals {
      type        = "AWS"
      identifiers = ["arn:aws:iam::${data.aws_caller_identity.this.account_id}:root"]
    }
  }

  statement {
    sid       = "LogsCifraLosRegistrosDeLaRed"
    actions   = ["kms:Encrypt", "kms:Decrypt", "kms:ReEncrypt*", "kms:GenerateDataKey*", "kms:Describe*"]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["logs.${data.aws_region.this.region}.amazonaws.com"]
    }

    condition {
      test     = "ArnEquals"
      variable = "kms:EncryptionContext:aws:logs:arn"
      values   = ["arn:aws:logs:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:log-group:/${var.proyecto}/${var.entorno}/red/flujo"]
    }
  }
}

resource "aws_kms_key" "this" {
  description             = "Cifra los registros del tráfico de la red de ${local.nombre}."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave.json

  tags = {
    Name = "${local.nombre}-red"
  }
}

resource "aws_kms_alias" "this" {
  name          = "alias/${local.nombre}-red"
  target_key_id = aws_kms_key.this.key_id
}

resource "aws_cloudwatch_log_group" "flujo" {
  name              = "/${var.proyecto}/${var.entorno}/red/flujo"
  retention_in_days = var.retencion_logs_dias
  kms_key_id        = aws_kms_key.this.arn

  tags = {
    Name = "${local.nombre}-red-flujo"
  }
}

data "aws_iam_policy_document" "confianza_flujo" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["vpc-flow-logs.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = ["arn:aws:ec2:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:vpc-flow-log/*"]
    }
  }
}

data "aws_iam_policy_document" "permisos_flujo" {
  statement {
    sid       = "EscribirRegistrosDeLaRed"
    actions   = ["logs:CreateLogStream", "logs:PutLogEvents", "logs:DescribeLogStreams"]
    resources = ["${aws_cloudwatch_log_group.flujo.arn}:*"]
  }
}

resource "aws_iam_role" "flujo" {
  name               = "${local.nombre}-red-flujo"
  description        = "Lo asume el servicio de registros de tráfico para escribir en su grupo de CloudWatch."
  assume_role_policy = data.aws_iam_policy_document.confianza_flujo.json

  tags = {
    Name = "${local.nombre}-red-flujo"
  }
}

resource "aws_iam_role_policy" "flujo" {
  name   = "escribir-registros"
  role   = aws_iam_role.flujo.id
  policy = data.aws_iam_policy_document.permisos_flujo.json
}

resource "aws_flow_log" "this" {
  vpc_id                   = aws_vpc.this.id
  traffic_type             = "ALL"
  log_destination_type     = "cloud-watch-logs"
  log_destination          = aws_cloudwatch_log_group.flujo.arn
  iam_role_arn             = aws_iam_role.flujo.arn
  max_aggregation_interval = 60

  tags = {
    Name = local.nombre
  }
}
