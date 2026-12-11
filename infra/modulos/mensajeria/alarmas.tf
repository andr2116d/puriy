# Un mensaje en la cola de errores ya agotó sus reintentos: alguien tiene que mirarlo. La alarma
# suena con el primero y no espera a que se acumulen. Su nombre lleva el tema porque observacion
# nombra <entorno>-<función>-errores la alarma de errores de la Lambda que lee la cola.
resource "aws_cloudwatch_metric_alarm" "errores" {
  for_each = var.colas

  alarm_name          = "${local.nombre}-${var.tema}-${each.key}-errores"
  alarm_description   = "Hay mensajes de ${var.tema} que ${each.key} no pudo procesar tras agotar sus reintentos."
  namespace           = "AWS/SQS"
  metric_name         = "ApproximateNumberOfMessagesVisible"
  statistic           = "Maximum"
  period              = 60
  evaluation_periods  = 1
  comparison_operator = "GreaterThanThreshold"
  threshold           = 0
  treat_missing_data  = "notBreaching"
  alarm_actions       = var.acciones_alarma

  dimensions = {
    QueueName = aws_sqs_queue.errores[each.key].name
  }

  tags = {
    Name = "${local.nombre}-${each.key}-errores"
  }
}
