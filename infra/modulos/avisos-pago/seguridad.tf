# Solo API Gateway asume el rol. La confianza no lleva la cuenta ni la API de origen porque API
# Gateway no las manda al asumir el rol de una integración, y con ellas cada aviso responde 500. El
# rol igual solo puede dejar mensajes en esta cola.
data "aws_iam_policy_document" "confianza_api" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["apigateway.amazonaws.com"]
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
