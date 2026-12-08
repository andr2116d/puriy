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
    sid       = "LogsCifraLosRegistrosDeLaBase"
    actions   = ["kms:Encrypt", "kms:Decrypt", "kms:ReEncrypt*", "kms:GenerateDataKey*", "kms:Describe*"]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["logs.${data.aws_region.this.region}.amazonaws.com"]
    }

    condition {
      test     = "ArnLike"
      variable = "kms:EncryptionContext:aws:logs:arn"
      values   = ["arn:aws:logs:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:log-group:/aws/rds/instance/${local.nombre}/*"]
    }
  }
}

resource "aws_kms_key" "this" {
  description             = "Cifra el disco, los respaldos, la contraseña del administrador y los logs de la base de ${local.nombre}."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave.json

  tags = {
    Name = "${local.nombre}-base-datos"
  }
}

resource "aws_kms_alias" "this" {
  name          = "alias/${local.nombre}-base-datos"
  target_key_id = aws_kms_key.this.key_id
}

# Sin reglas de salida: la base solo responde, nunca abre conexiones.
resource "aws_security_group" "this" {
  name        = "${local.nombre}-base-datos"
  description = "Entrada a PostgreSQL solo desde los grupos permitidos."
  vpc_id      = var.vpc_id

  tags = {
    Name = "${local.nombre}-base-datos"
  }
}

resource "aws_vpc_security_group_ingress_rule" "postgres" {
  for_each = var.grupos_permitidos_ids

  security_group_id            = aws_security_group.this.id
  description                  = "PostgreSQL desde un grupo permitido."
  ip_protocol                  = "tcp"
  from_port                    = 5432
  to_port                      = 5432
  referenced_security_group_id = each.value

  tags = {
    Name = "${local.nombre}-base-datos-${each.value}"
  }
}

# RDS escribe en estos grupos por su nombre; se crean antes que la base para que nazcan cifrados.
resource "aws_cloudwatch_log_group" "postgresql" {
  name              = "/aws/rds/instance/${local.nombre}/postgresql"
  retention_in_days = 365
  kms_key_id        = aws_kms_key.this.arn

  tags = {
    Name = "${local.nombre}-base-datos-postgresql"
  }
}

resource "aws_cloudwatch_log_group" "upgrade" {
  name              = "/aws/rds/instance/${local.nombre}/upgrade"
  retention_in_days = 365
  kms_key_id        = aws_kms_key.this.arn

  tags = {
    Name = "${local.nombre}-base-datos-upgrade"
  }
}

data "aws_iam_policy_document" "confianza_monitoreo" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["monitoring.rds.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }

    condition {
      test     = "ArnEquals"
      variable = "aws:SourceArn"
      values   = ["arn:aws:rds:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:db:${local.nombre}"]
    }
  }
}

# RDS guarda las métricas del sistema operativo de todas las bases de la cuenta en un mismo grupo
# de logs, RDSOSMetrics, que crea él mismo con 30 días de vencimiento.
data "aws_iam_policy_document" "permisos_monitoreo" {
  statement {
    sid       = "CrearElGrupoDeMetricas"
    actions   = ["logs:CreateLogGroup", "logs:PutRetentionPolicy"]
    resources = ["arn:aws:logs:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:log-group:RDSOSMetrics"]
  }

  statement {
    sid       = "EscribirLasMetricas"
    actions   = ["logs:CreateLogStream", "logs:PutLogEvents", "logs:DescribeLogStreams", "logs:GetLogEvents"]
    resources = ["arn:aws:logs:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:log-group:RDSOSMetrics:log-stream:*"]
  }
}

resource "aws_iam_role" "monitoreo" {
  name               = "${local.nombre}-base-datos-monitoreo"
  description        = "Lo asume el monitoreo mejorado de RDS para escribir las métricas del sistema operativo de la base."
  assume_role_policy = data.aws_iam_policy_document.confianza_monitoreo.json

  tags = {
    Name = "${local.nombre}-base-datos-monitoreo"
  }
}

resource "aws_iam_role_policy" "monitoreo" {
  name   = "escribir-metricas"
  role   = aws_iam_role.monitoreo.id
  policy = data.aws_iam_policy_document.permisos_monitoreo.json
}
