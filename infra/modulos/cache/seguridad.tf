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
}

resource "aws_kms_key" "this" {
  description             = "Cifra lo que guarda la caché de ${local.nombre} y su contraseña."
  enable_key_rotation     = true
  deletion_window_in_days = 30
  policy                  = data.aws_iam_policy_document.llave.json

  tags = {
    Name = "${local.nombre}-cache"
  }
}

resource "aws_kms_alias" "this" {
  name          = "alias/${local.nombre}-cache"
  target_key_id = aws_kms_key.this.key_id
}

# Sin reglas de salida: la caché solo responde, nunca abre conexiones.
resource "aws_security_group" "this" {
  name        = "${local.nombre}-cache"
  description = "Entrada a Valkey solo desde los grupos permitidos."
  vpc_id      = var.vpc_id

  tags = {
    Name = "${local.nombre}-cache"
  }
}

resource "aws_vpc_security_group_ingress_rule" "valkey" {
  for_each = var.grupos_permitidos_ids

  security_group_id            = aws_security_group.this.id
  description                  = "Valkey desde un grupo permitido."
  ip_protocol                  = "tcp"
  from_port                    = local.puerto
  to_port                      = local.puerto
  referenced_security_group_id = each.value

  tags = {
    Name = "${local.nombre}-cache-${each.key}"
  }
}

resource "aws_secretsmanager_secret" "this" {
  #checkov:skip=CKV2_AWS_57:la contraseña de Valkey no se rota sola; se cambia subiendo secret_string_wo_version y auth_token_wo_version

  name                    = "${local.nombre}-cache"
  description             = "Contraseña de Valkey de ${local.nombre}."
  kms_key_id              = aws_kms_key.this.arn
  recovery_window_in_days = var.proteccion_borrado_habilitada ? 7 : 0

  tags = {
    Name = "${local.nombre}-cache"
  }
}

# La contraseña nace aquí y va al secreto y a Valkey sin pasar por el plan ni quedar en el estado.
# Sin símbolos, porque ElastiCache no acepta algunos, como / o @.
ephemeral "aws_secretsmanager_random_password" "this" {
  password_length     = 64
  exclude_punctuation = true
}

# El pipeline no puede leer secretos, así que Valkey no puede tomar la contraseña del secreto. Si
# la caché se vuelve a crear con una contraseña nueva, el secreto se reescribe con esa misma.
resource "aws_secretsmanager_secret_version" "this" {
  secret_id                = aws_secretsmanager_secret.this.id
  secret_string_wo         = ephemeral.aws_secretsmanager_random_password.this.random_password
  secret_string_wo_version = local.version_contrasena

  lifecycle {
    replace_triggered_by = [aws_elasticache_replication_group.this.id]
  }
}
