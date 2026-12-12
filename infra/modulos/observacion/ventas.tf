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

# Cada venta y cada anulación espera aquí su comprobante. Si el mensaje más viejo lleva 15 minutos,
# la Lambda no está procesando: una anulación sin nota de crédito deja una devolución sin cerrar.
resource "aws_cloudwatch_metric_alarm" "comprobantes_atrasados" {
  alarm_name          = "${local.nombre}-comprobantes-atrasados"
  alarm_description   = "El mensaje más viejo de la cola de comprobantes espera 15 minutos o más: las ventas y las anulaciones no están emitiendo su comprobante."
  namespace           = "AWS/SQS"
  metric_name         = "ApproximateAgeOfOldestMessage"
  statistic           = "Maximum"
  comparison_operator = "GreaterThanOrEqualToThreshold"
  threshold           = 900
  period              = 300
  evaluation_periods  = 1
  treat_missing_data  = "notBreaching"
  actions_enabled     = true
  alarm_actions       = [aws_sns_topic.this.arn]
  ok_actions          = [aws_sns_topic.this.arn]

  dimensions = {
    QueueName = element(split(":", var.cola_comprobantes_arn), 5)
  }

  tags = {
    Name = "${local.nombre}-comprobantes-atrasados"
  }
}
# Cada conciliación registra cuántos pagos siguen sin resolver pasados 15 minutos. Uno solo ya es una
# venta que nadie sabe si se cobró, y el supervisor debe resolverla a mano.
resource "aws_cloudwatch_log_metric_filter" "pagos_atrasados" {
  count = var.conciliacion == null ? 0 : 1

  name           = "${local.nombre}-pagos-atrasados"
  log_group_name = var.conciliacion.grupo_logs_name
  pattern        = "{ $.msg = \"conciliación terminada\" }"

  metric_transformation {
    name      = "PagosAtrasados"
    namespace = "${local.nombre}/ventas"
    value     = "$.atrasados"
  }
}

resource "aws_cloudwatch_metric_alarm" "pagos_atrasados" {
  count = var.conciliacion == null ? 0 : 1

  alarm_name          = "${local.nombre}-pagos-atrasados"
  alarm_description   = "Un pago lleva más de 15 minutos sin resolver: la conciliación no logró saber si se cobró y el supervisor debe revisarlo."
  namespace           = aws_cloudwatch_log_metric_filter.pagos_atrasados[0].metric_transformation[0].namespace
  metric_name         = aws_cloudwatch_log_metric_filter.pagos_atrasados[0].metric_transformation[0].name
  statistic           = "Maximum"
  comparison_operator = "GreaterThanOrEqualToThreshold"
  threshold           = 1
  period              = 300
  evaluation_periods  = 1
  treat_missing_data  = "notBreaching"
  actions_enabled     = true
  alarm_actions       = [aws_sns_topic.this.arn]
  ok_actions          = [aws_sns_topic.this.arn]

  tags = {
    Name = "${local.nombre}-pagos-atrasados"
  }
}

# Un aviso que falló cinco veces ya no se atiende solo; la conciliación igual resuelve su pago, pero
# algo en la Lambda de avisos está fallando.
resource "aws_cloudwatch_metric_alarm" "avisos_con_errores" {
  count = var.conciliacion == null ? 0 : 1

  alarm_name          = "${local.nombre}-avisos-pago-errores"
  alarm_description   = "La cola de errores de los avisos de pago tiene mensajes: la Lambda que los atiende falló cinco veces con alguno."
  namespace           = "AWS/SQS"
  metric_name         = "ApproximateNumberOfMessagesVisible"
  statistic           = "Maximum"
  comparison_operator = "GreaterThanOrEqualToThreshold"
  threshold           = 1
  period              = 300
  evaluation_periods  = 1
  treat_missing_data  = "notBreaching"
  actions_enabled     = true
  alarm_actions       = [aws_sns_topic.this.arn]
  ok_actions          = [aws_sns_topic.this.arn]

  dimensions = {
    QueueName = element(split(":", var.conciliacion.cola_errores_avisos_arn), 5)
  }

  tags = {
    Name = "${local.nombre}-avisos-pago-errores"
  }
}

# Cuando anula una venta, la API devuelve el dinero por la pasarela. Si la pasarela falla, la venta
# queda anulada y la devolución pendiente, y la API lo anota para que la conciliación lo reintente.
# Aquí solo se cuenta ese aviso; la alarma que lo vigila va aparte.
resource "aws_cloudwatch_log_metric_filter" "devolucion_pendiente" {
  name           = "${local.nombre}-devolucion-pendiente"
  log_group_name = var.grupo_logs_api_name
  pattern        = "{ $.msg = \"devolución pendiente\" }"

  metric_transformation {
    name      = "DevolucionesPendientes"
    namespace = "${local.nombre}/ventas"
    value     = "1"
  }
}

# La conciliación vuelve a pedir la devolución cada 5 minutos y anota lo mismo si la pasarela sigue sin
# responder. Cuenta en la misma métrica, así la alarma sigue sonando hasta que el dinero vuelve.
resource "aws_cloudwatch_log_metric_filter" "devolucion_sigue_pendiente" {
  count = var.conciliacion == null ? 0 : 1

  name           = "${local.nombre}-devolucion-sigue-pendiente"
  log_group_name = var.conciliacion.grupo_logs_name
  pattern        = aws_cloudwatch_log_metric_filter.devolucion_pendiente.pattern

  metric_transformation {
    name      = aws_cloudwatch_log_metric_filter.devolucion_pendiente.metric_transformation[0].name
    namespace = aws_cloudwatch_log_metric_filter.devolucion_pendiente.metric_transformation[0].namespace
    value     = "1"
  }
}

# Una sola devolución pendiente ya es un cliente esperando su dinero. Se mira de a 10 minutos, el doble
# de lo que tarda cada reintento, para que no se apague entre uno y otro. Sin anulaciones fallidas no hay
# datos, y eso es lo normal: un dato que falta no cuenta como alarma.
resource "aws_cloudwatch_metric_alarm" "devolucion_pendiente" {
  alarm_name          = "${local.nombre}-devolucion-pendiente"
  alarm_description   = "Una anulación quedó con la devolución pendiente porque la pasarela falló. La conciliación la vuelve a pedir cada 5 minutos y la alarma se apaga cuando el dinero vuelve; si no se apaga, se devuelve a mano."
  namespace           = aws_cloudwatch_log_metric_filter.devolucion_pendiente.metric_transformation[0].namespace
  metric_name         = aws_cloudwatch_log_metric_filter.devolucion_pendiente.metric_transformation[0].name
  statistic           = "Sum"
  comparison_operator = "GreaterThanOrEqualToThreshold"
  threshold           = 1
  period              = 600
  evaluation_periods  = 1
  treat_missing_data  = "notBreaching"
  actions_enabled     = true
  alarm_actions       = [aws_sns_topic.this.arn]
  ok_actions          = [aws_sns_topic.this.arn]

  tags = {
    Name = "${local.nombre}-devolucion-pendiente"
  }
}

# La API anota «venta fallida» cuando no pudo terminar una venta por un error suyo, sea de la web, de
# la terminal o de un enlace de pago. Una tarjeta rechazada no cuenta: esa venta la decidió el banco.
resource "aws_cloudwatch_log_metric_filter" "ventas_fallidas" {
  name           = "${local.nombre}-ventas-fallidas"
  log_group_name = var.grupo_logs_api_name
  pattern        = "{ $.msg = \"venta fallida\" }"

  metric_transformation {
    name      = "VentasFallidas"
    namespace = "${local.nombre}/ventas"
    value     = "1"
  }
}

# Una sola falla puede ser un corte de un segundo y quien vende lo intenta de nuevo. Tres en 5 minutos
# ya son una terminal que no puede vender. Sin fallas no hay datos, y eso es lo normal.
resource "aws_cloudwatch_metric_alarm" "ventas_fallidas" {
  alarm_name          = "${local.nombre}-ventas-fallidas"
  alarm_description   = "La API no pudo terminar 3 o más ventas en 5 minutos, en la web, en la terminal o con un enlace de pago."
  namespace           = aws_cloudwatch_log_metric_filter.ventas_fallidas.metric_transformation[0].namespace
  metric_name         = aws_cloudwatch_log_metric_filter.ventas_fallidas.metric_transformation[0].name
  statistic           = "Sum"
  comparison_operator = "GreaterThanOrEqualToThreshold"
  threshold           = 3
  period              = 300
  evaluation_periods  = 1
  treat_missing_data  = "notBreaching"
  actions_enabled     = true
  alarm_actions       = [aws_sns_topic.this.arn]
  ok_actions          = [aws_sns_topic.this.arn]

  tags = {
    Name = "${local.nombre}-ventas-fallidas"
  }
}
