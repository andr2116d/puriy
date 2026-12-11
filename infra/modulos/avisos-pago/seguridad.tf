# Solo esta API asume el rol, en nombre de esta cuenta.
data "aws_iam_policy_document" "confianza_api" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["apigateway.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.this.account_id]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = ["${aws_api_gateway_rest_api.this.execution_arn}/*"]
    }
  }
}

resource "aws_iam_role" "api" {
  name               = "${local.nombre}-avisos-pago-api"
  description        = "Rol con el que la API de avisos de pago deja cada aviso en su cola."
  assume_role_policy = data.aws_iam_policy_document.confianza_api.json

  tags = {
    Name = "${local.nombre}-avisos-pago-api"
  }
}

data "aws_iam_policy_document" "dejar_avisos" {
  statement {
    sid       = "DejarAvisosEnLaCola"
    actions   = ["sqs:SendMessage"]
    resources = [aws_sqs_queue.avisos.arn]
  }
}

resource "aws_iam_role_policy" "api" {
  name   = "dejar-avisos-en-la-cola"
  role   = aws_iam_role.api.id
  policy = data.aws_iam_policy_document.dejar_avisos.json
}

# Las dos Lambdas solo salen por HTTPS, a los servicios de AWS y a la pasarela, y a PostgreSQL en el
# proxy. Nadie entra a ellas.
resource "aws_security_group" "this" {
  #checkov:skip=CKV2_AWS_5:el entorno lo pone en la red de las Lambdas, que la revisión del módulo no ve
  count = var.red == null ? 0 : 1

  name        = "${local.nombre}-pagos-en-revision"
  description = "Salida de las Lambdas que atienden los avisos de pago y concilian: HTTPS y PostgreSQL en el RDS Proxy."
  vpc_id      = var.red.vpc_id

  tags = {
    Name = "${local.nombre}-pagos-en-revision"
  }
}

#trivy:ignore:AWS-0104 la salida es solo HTTPS, por el NAT, y el filtro de DNS de la red solo resuelve AWS y la pasarela
resource "aws_vpc_security_group_egress_rule" "https" {
  count = var.red == null ? 0 : 1

  security_group_id = aws_security_group.this[0].id
  description       = "HTTPS a los servicios de AWS y a la pasarela por el NAT."
  ip_protocol       = "tcp"
  from_port         = 443
  to_port           = 443
  cidr_ipv4         = "0.0.0.0/0"

  tags = {
    Name = "${local.nombre}-pagos-en-revision-https"
  }
}

resource "aws_vpc_security_group_egress_rule" "proxy" {
  count = var.red == null ? 0 : 1

  security_group_id            = aws_security_group.this[0].id
  description                  = "PostgreSQL en el RDS Proxy."
  ip_protocol                  = "tcp"
  from_port                    = 5432
  to_port                      = 5432
  referenced_security_group_id = var.proxy_grupo_seguridad_id

  tags = {
    Name = "${local.nombre}-pagos-en-revision-proxy"
  }
}
