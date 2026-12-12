# El balanceador mide todas las rutas juntas, así que un panel lento se pierde entre las búsquedas.
# Por eso la API anota cuánto tardó cada pedido del panel, y de ahí sale su propia métrica.
resource "aws_cloudwatch_log_metric_filter" "panel" {
  name           = "${local.nombre}-panel-pasajero"
  log_group_name = var.grupo_logs_api_name
  pattern        = "{ $.msg = \"panel del pasajero atendido\" }"

  metric_transformation {
    name      = "DuracionDelPanel"
    namespace = "${local.nombre}/panel"
    value     = "$.duracionMs"
    unit      = "Milliseconds"
  }
}

# Sin nadie en el panel no hay tiempos que medir, por eso un dato que falta no cuenta como alarma.
resource "aws_cloudwatch_metric_alarm" "panel_lento" {
  alarm_name          = "${local.nombre}-panel-lento"
  alarm_description   = "El p95 del panel del pasajero pasó de 2 segundos en 3 de los últimos 5 minutos."
  namespace           = aws_cloudwatch_log_metric_filter.panel.metric_transformation[0].namespace
  metric_name         = aws_cloudwatch_log_metric_filter.panel.metric_transformation[0].name
  extended_statistic  = "p95"
  unit                = "Milliseconds"
  comparison_operator = "GreaterThanThreshold"
  threshold           = 2000
  period              = 60
  evaluation_periods  = 5
  datapoints_to_alarm = 3
  treat_missing_data  = "notBreaching"
  actions_enabled     = true
  alarm_actions       = [aws_sns_topic.this.arn]
  ok_actions          = [aws_sns_topic.this.arn]

  tags = {
    Name = "${local.nombre}-panel-lento"
  }
}
