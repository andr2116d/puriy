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
    sid       = "LogsCifraLosRegistrosDeLaApi"
    actions   = ["kms:Encrypt", "kms:Decrypt", "kms:ReEncrypt*", "kms:GenerateDataKey*", "kms:Describe*"]
    resources = ["*"]

    principals {
      type        = "Service"
      identifiers = ["logs.${data.aws_region.this.region}.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "kms:EncryptionContext:aws:logs:arn"
      values   = ["arn:aws:logs:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:log-group:${local.grupo_logs}"]
    }
  }
}

resource "aws_kms_key" "this" {
  description             = "Cifra los logs de la API de ${local.nombre}."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave.json

  tags = {
    Name = "${local.nombre}-api"
  }
}

resource "aws_kms_alias" "this" {
  name          = "alias/${local.nombre}-api"
  target_key_id = aws_kms_key.this.key_id
}

resource "aws_cloudwatch_log_group" "this" {
  #checkov:skip=CKV_AWS_338:cada entorno elige la retención: prod guarda un año, y dev y qa menos porque solo registran pruebas
  name              = local.grupo_logs
  retention_in_days = var.retencion_logs_dias
  kms_key_id        = aws_kms_key.this.arn

  tags = {
    Name = "${local.nombre}-api"
  }
}

resource "aws_security_group" "tareas" {
  name        = "${local.nombre}-api"
  description = "Tareas de la API: entran solo desde el balanceador y salen solo por HTTPS a AWS."
  vpc_id      = var.vpc_id

  tags = {
    Name = "${local.nombre}-api"
  }
}

resource "aws_vpc_security_group_ingress_rule" "tareas" {
  security_group_id            = aws_security_group.tareas.id
  description                  = "La API desde el balanceador."
  ip_protocol                  = "tcp"
  from_port                    = local.puerto
  to_port                      = local.puerto
  referenced_security_group_id = aws_security_group.balanceador.id

  tags = {
    Name = "${local.nombre}-api-balanceador"
  }
}

#trivy:ignore:AWS-0104 la salida es solo HTTPS y el filtro de DNS de la red solo resuelve AWS y la pasarela de pago
resource "aws_vpc_security_group_egress_rule" "https" {
  security_group_id = aws_security_group.tareas.id
  description       = var.salida_internet_habilitada ? "HTTPS a internet por el NAT." : "HTTPS a los endpoints privados de AWS dentro de la VPC."
  ip_protocol       = "tcp"
  from_port         = 443
  to_port           = 443
  cidr_ipv4         = var.salida_internet_habilitada ? "0.0.0.0/0" : var.vpc_cidr_block

  tags = {
    Name = "${local.nombre}-api-https"
  }
}

# ECR guarda las capas de las imágenes en S3, que se alcanza por el endpoint gateway de la red.
data "aws_ec2_managed_prefix_list" "s3" {
  name = "com.amazonaws.${data.aws_region.this.region}.s3"
}

resource "aws_vpc_security_group_egress_rule" "s3" {
  count = var.salida_internet_habilitada ? 0 : 1

  security_group_id = aws_security_group.tareas.id
  description       = "HTTPS a S3 para bajar las capas de la imagen."
  ip_protocol       = "tcp"
  from_port         = 443
  to_port           = 443
  prefix_list_id    = data.aws_ec2_managed_prefix_list.s3.id

  tags = {
    Name = "${local.nombre}-api-s3"
  }
}

data "aws_iam_policy_document" "confianza_tareas" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["ecs-tasks.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = ["arn:aws:ecs:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:*"]
    }
  }
}

# Pedir el permiso para entrar a ECR no se puede limitar a un repositorio; bajar las capas sí. Lo
# usan la API y el trabajador.
data "aws_iam_policy_document" "bajar_imagen_y_escribir_logs" {
  #checkov:skip=CKV_AWS_356:ecr:GetAuthorizationToken no acepta un recurso, AWS lo exige sobre *
  statement {
    sid       = "EntrarAEcr"
    actions   = ["ecr:GetAuthorizationToken"]
    resources = ["*"]
  }

  statement {
    sid       = "BajarLaImagen"
    actions   = ["ecr:BatchCheckLayerAvailability", "ecr:BatchGetImage", "ecr:GetDownloadUrlForLayer"]
    resources = [var.repositorio_imagen_arn]
  }

  statement {
    sid       = "EscribirLogs"
    actions   = ["logs:CreateLogStream", "logs:PutLogEvents"]
    resources = ["${aws_cloudwatch_log_group.this.arn}:*"]
  }
}

data "aws_iam_policy_document" "permisos_ejecucion" {
  source_policy_documents = [data.aws_iam_policy_document.bajar_imagen_y_escribir_logs.json]

  # ECS lee el secreto del administrador al arrancar la tarea y se lo da solo al contenedor de
  # migraciones; la API nunca lo ve.
  statement {
    sid       = "LeerElSecretoDelAdministrador"
    actions   = ["secretsmanager:GetSecretValue"]
    resources = [var.base_datos.secreto_administrador_arn]
  }

  statement {
    sid       = "DescifrarElSecreto"
    actions   = ["kms:Decrypt"]
    resources = [var.base_datos.llave_arn]

    condition {
      test     = "StringEquals"
      variable = "kms:ViaService"
      values   = ["secretsmanager.${data.aws_region.this.region}.amazonaws.com"]
    }
  }

  # La contraseña de Valkey también la lee ECS al arrancar, y se la da solo al contenedor de la API.
  dynamic "statement" {
    for_each = var.cache == null ? [] : [var.cache]

    content {
      sid       = "LeerElSecretoDeLaCache"
      actions   = ["secretsmanager:GetSecretValue"]
      resources = [statement.value.secreto_arn]
    }
  }

  dynamic "statement" {
    for_each = var.cache == null ? [] : [var.cache]

    content {
      sid       = "DescifrarElSecretoDeLaCache"
      actions   = ["kms:Decrypt"]
      resources = [statement.value.llave_arn]

      condition {
        test     = "StringEquals"
        variable = "kms:ViaService"
        values   = ["secretsmanager.${data.aws_region.this.region}.amazonaws.com"]
      }
    }
  }
}

resource "aws_iam_role" "ejecucion" {
  name               = "${local.nombre}-api-ejecucion"
  description        = "Lo asume ECS para bajar la imagen de la API y escribir sus logs."
  assume_role_policy = data.aws_iam_policy_document.confianza_tareas.json

  tags = {
    Name = "${local.nombre}-api-ejecucion"
  }
}

resource "aws_iam_role_policy" "ejecucion" {
  name   = "bajar-imagen-y-escribir-logs"
  role   = aws_iam_role.ejecucion.id
  policy = data.aws_iam_policy_document.permisos_ejecucion.json
}

resource "aws_iam_role" "tarea" {
  name               = "${local.nombre}-api-tarea"
  description        = "Lo asume la API para llamar a otros servicios de AWS."
  assume_role_policy = data.aws_iam_policy_document.confianza_tareas.json

  tags = {
    Name = "${local.nombre}-api-tarea"
  }
}

# El permiso nombra al usuario de la base por el ID interno de RDS, así solo vale para puriy_api en
# la base de este entorno.
data "aws_iam_policy_document" "permisos_tarea" {
  statement {
    sid       = "EntrarALaBaseComoPuriyApi"
    actions   = ["rds-db:connect"]
    resources = ["arn:aws:rds-db:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:dbuser:${var.base_datos.resource_id}/${local.usuario_base_datos}"]
  }
}

resource "aws_iam_role_policy" "tarea" {
  name   = "entrar-a-la-base"
  role   = aws_iam_role.tarea.id
  policy = data.aws_iam_policy_document.permisos_tarea.json
}

resource "aws_vpc_security_group_egress_rule" "base_datos" {
  security_group_id            = aws_security_group.tareas.id
  description                  = "PostgreSQL en la base."
  ip_protocol                  = "tcp"
  from_port                    = 5432
  to_port                      = 5432
  referenced_security_group_id = var.base_datos.grupo_seguridad_id

  tags = {
    Name = "${local.nombre}-api-base-datos"
  }
}

resource "aws_vpc_security_group_egress_rule" "cache" {
  count = var.cache == null ? 0 : 1

  security_group_id            = aws_security_group.tareas.id
  description                  = "Valkey en la cache."
  ip_protocol                  = "tcp"
  from_port                    = var.cache.puerto
  to_port                      = var.cache.puerto
  referenced_security_group_id = var.cache.grupo_seguridad_id

  tags = {
    Name = "${local.nombre}-api-cache"
  }
}
