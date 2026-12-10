# La API anota «pago en revisión» cuando no sabe qué pasó con el dinero: la venta ni se confirmó ni
# se rechazó. Un solo caso ya necesita que alguien lo resuelva.
resource "aws_cloudwatch_log_metric_filter" "pagos_en_revision" {
  name           = "${local.nombre}-pagos-en-revision"
  log_group_name = var.grupo_logs_api_name
  pattern        = "{ $.msg = \"pago en revisión\" }"

  metric_transformation {
    name      = "PagosEnRevision"
    namespace = "${local.nombre}/ventas"
    value     = "1"
  }
}

# Sin pagos en revisión no hay datos, y eso es lo normal: un dato que falta no cuenta como alarma.
resource "aws_cloudwatch_metric_alarm" "pagos_en_revision" {
  alarm_name          = "${local.nombre}-pagos-en-revision"
  alarm_description   = "Un pago quedó en revisión: la API no supo si el dinero se cobró y hay que resolverlo."
  namespace           = aws_cloudwatch_log_metric_filter.pagos_en_revision.metric_transformation[0].namespace
  metric_name         = aws_cloudwatch_log_metric_filter.pagos_en_revision.metric_transformation[0].name
  statistic           = "Sum"
  comparison_operator = "GreaterThanOrEqualToThreshold"
  threshold           = 1
  period              = 300
  evaluation_periods  = 1
  treat_missing_data  = "notBreaching"
  actions_enabled     = true
  alarm_actions       = [aws_sns_topic.this.arn]
  ok_actions          = [aws_sns_topic.this.arn]

  tags = {
    Name = "${local.nombre}-pagos-en-revision"
  }
}