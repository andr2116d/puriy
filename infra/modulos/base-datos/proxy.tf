locals {
  con_proxy = length(var.clientes_proxy_ids) > 0
}

# El proxy entra a la base con IAM, igual que sus clientes entran al proxy: no guarda contraseñas.
data "aws_iam_policy_document" "proxy_confianza" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["rds.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }
  }
}

data "aws_iam_policy_document" "proxy" {
  statement {
    sid       = "EntrarALaBaseConLosUsuariosDeclarados"
    actions   = ["rds-db:connect"]
    resources = [for usuario in var.usuarios_proxy : "arn:aws:rds-db:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:dbuser:${aws_db_instance.this.resource_id}/${usuario}"]
  }
}

resource "aws_iam_role" "proxy" {
  count = local.con_proxy ? 1 : 0

  name               = "${local.nombre}-base-datos-proxy"
  description        = "Lo asume el RDS Proxy de ${local.nombre} para entrar a la base con IAM."
  assume_role_policy = data.aws_iam_policy_document.proxy_confianza.json

  tags = {
    Name = "${local.nombre}-base-datos-proxy"
  }
}

resource "aws_iam_role_policy" "proxy" {
  count = local.con_proxy ? 1 : 0

  name   = "entrar-a-la-base"
  role   = aws_iam_role.proxy[0].id
  policy = data.aws_iam_policy_document.proxy.json
}

resource "aws_security_group" "proxy" {
  #checkov:skip=CKV2_AWS_5:va en vpc_security_group_ids del RDS Proxy, que la revisión no reconoce como recurso que usa el grupo
  count = local.con_proxy ? 1 : 0

  name        = "${local.nombre}-base-datos-proxy"
  description = "Entrada al RDS Proxy solo desde sus clientes, y salida solo a la base."
  vpc_id      = var.vpc_id

  tags = {
    Name = "${local.nombre}-base-datos-proxy"
  }
}

resource "aws_vpc_security_group_ingress_rule" "proxy_clientes" {
  for_each = var.clientes_proxy_ids

  security_group_id            = aws_security_group.proxy[0].id
  description                  = "PostgreSQL desde un cliente del proxy."
  ip_protocol                  = "tcp"
  from_port                    = 5432
  to_port                      = 5432
  referenced_security_group_id = each.value

  tags = {
    Name = "${local.nombre}-base-datos-proxy-${each.key}"
  }
}

resource "aws_vpc_security_group_egress_rule" "proxy_base" {
  count = local.con_proxy ? 1 : 0

  security_group_id            = aws_security_group.proxy[0].id
  description                  = "PostgreSQL en la base."
  ip_protocol                  = "tcp"
  from_port                    = 5432
  to_port                      = 5432
  referenced_security_group_id = aws_security_group.this.id

  tags = {
    Name = "${local.nombre}-base-datos-proxy-salida"
  }
}

resource "aws_vpc_security_group_ingress_rule" "postgres_desde_proxy" {
  count = local.con_proxy ? 1 : 0

  security_group_id            = aws_security_group.this.id
  description                  = "PostgreSQL desde el RDS Proxy."
  ip_protocol                  = "tcp"
  from_port                    = 5432
  to_port                      = 5432
  referenced_security_group_id = aws_security_group.proxy[0].id

  tags = {
    Name = "${local.nombre}-base-datos-desde-proxy"
  }
}

resource "aws_db_proxy" "this" {
  count = local.con_proxy ? 1 : 0

  name                   = local.nombre
  engine_family          = "POSTGRESQL"
  default_auth_scheme    = "IAM_AUTH"
  require_tls            = true
  idle_client_timeout    = 1800
  role_arn               = aws_iam_role.proxy[0].arn
  vpc_subnet_ids         = var.subred_ids
  vpc_security_group_ids = [aws_security_group.proxy[0].id]

  tags = {
    Name = local.nombre
  }

  depends_on = [aws_iam_role_policy.proxy]
}

# La mitad de las conexiones de la base, así la API siempre tiene las suyas aunque las Lambdas
# lleguen todas juntas.
resource "aws_db_proxy_default_target_group" "this" {
  count = local.con_proxy ? 1 : 0

  db_proxy_name = aws_db_proxy.this[0].name

  connection_pool_config {
    max_connections_percent = 50
  }
}

resource "aws_db_proxy_target" "this" {
  count = local.con_proxy ? 1 : 0

  db_proxy_name          = aws_db_proxy.this[0].name
  target_group_name      = aws_db_proxy_default_target_group.this[0].name
  db_instance_identifier = aws_db_instance.this.identifier
}
