# Leer, borrar lo que se procesó y postergar lo que falló, para reintentar esperando cada vez más.
data "aws_iam_policy_document" "cola" {
  statement {
    sid       = "LeerSuCola"
    actions   = ["sqs:ChangeMessageVisibility", "sqs:DeleteMessage", "sqs:GetQueueAttributes", "sqs:ReceiveMessage"]
    resources = var.cola == null ? [] : [var.cola.arn]
  }
}

resource "aws_iam_role_policy" "cola" {
  count = var.cola == null ? 0 : 1

  name   = "leer-su-cola"
  role   = aws_iam_role.this.id
  policy = data.aws_iam_policy_document.cola.json
}

resource "aws_lambda_event_source_mapping" "cola" {
  count = var.cola == null ? 0 : 1

  event_source_arn        = var.cola.arn
  function_name           = aws_lambda_function.this.arn
  batch_size              = var.cola.lote
  function_response_types = ["ReportBatchItemFailures"]

  tags = {
    Name = local.nombre
  }

  # AWS revisa que el rol ya pueda leer la cola al conectarla.
  depends_on = [aws_iam_role_policy.cola]
}
