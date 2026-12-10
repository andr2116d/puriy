locals {
  # CloudWatch nombra al balanceador por el final de su ARN: app/<nombre>/<id>.
  balanceador = regex("loadbalancer/(.+)$", var.balanceador_arn)[0]

  alarmas_balanceador = {
    "api-5xx" = {
      metrica     = "HTTPCode_Target_5XX_Count"
      estadistica = "Sum"
      percentil   = null
      umbral      = 10
      descripcion = "La API respondió 10 o más errores 5xx por minuto en 3 de los últimos 5 minutos."
    }
    "balanceador-5xx" = {
      metrica     = "HTTPCode_ELB_5XX_Count"
      estadistica = "Sum"
      percentil   = null
      umbral      = 10
      descripcion = "El balanceador respondió 10 o más errores 5xx por minuto sin llegar a la API: no hay tareas sanas o no responden."
    }
    "api-latencia-p95" = {
      metrica     = "TargetResponseTime"
      estadistica = null
      percentil   = "p95"
      umbral      = 2
      descripcion = "El p95 del tiempo de respuesta de la API llegó a 2 segundos en 3 de los últimos 5 minutos."
    }
  }

  servicios = {
    api        = var.ecs_service_name
    trabajador = var.ecs_service_trabajador_name
  }

  # Sin tareas no hay datos, por eso ahí un dato que falta cuenta como alarma.
  senales_servicio = {
    cpu = {
      namespace   = "AWS/ECS"
      metrica     = "CPUUtilization"
      estadistica = "Average"
      comparacion = "GreaterThanThreshold"
      umbral      = 80
      faltantes   = "notBreaching"
      descripcion = "usa más del 80 % de su CPU"
    }
    memoria = {
      namespace   = "AWS/ECS"
      metrica     = "MemoryUtilization"
      estadistica = "Average"
      comparacion = "GreaterThanThreshold"
      umbral      = 80
      faltantes   = "notBreaching"
      descripcion = "usa más del 80 % de su memoria"
    }
    sin-tareas = {
      namespace   = "ECS/ContainerInsights"
      metrica     = "RunningTaskCount"
      estadistica = "Minimum"
      comparacion = "LessThanThreshold"
      umbral      = 1
      faltantes   = "breaching"
      descripcion = "no tiene ninguna tarea corriendo"
    }
  }

  alarmas_servicios = {
    for par in setproduct(keys(local.servicios), keys(local.senales_servicio)) :
    "${par[0]}-${par[1]}" => merge(local.senales_servicio[par[1]], {
      servicio    = local.servicios[par[0]]
      descripcion = "El servicio ${local.servicios[par[0]]} ${local.senales_servicio[par[1]].descripcion} en 3 de los últimos 5 minutos."
    })
  }

  senales_funcion = {
    errores = {
      metrica = "Errors"
      texto   = "errores"
    }
    limitada = {
      metrica = "Throttles"
      texto   = "invocaciones limitadas"
    }
  }

  alarmas_funciones = {
    for par in setproduct(keys(var.funciones), keys(local.senales_funcion)) :
    "${par[0]}-${par[1]}" => {
      funcion     = var.funciones[par[0]].lambda_function_name
      metrica     = local.senales_funcion[par[1]].metrica
      descripcion = "La Lambda ${var.funciones[par[0]].lambda_function_name} tuvo ${local.senales_funcion[par[1]].texto} en los últimos 5 minutos."
    }
  }
}

# Sin pedidos no hay errores ni demoras que avisar, por eso un dato que falta no cuenta como alarma.
resource "aws_cloudwatch_metric_alarm" "balanceador" {
  for_each = local.alarmas_balanceador

  alarm_name          = "${local.nombre}-${each.key}"
  alarm_description   = each.value.descripcion
  namespace           = "AWS/ApplicationELB"
  metric_name         = each.value.metrica
  statistic           = each.value.estadistica
  extended_statistic  = each.value.percentil
  comparison_operator = "GreaterThanOrEqualToThreshold"
  threshold           = each.value.umbral
  period              = 60
  evaluation_periods  = 5
  datapoints_to_alarm = 3
  treat_missing_data  = "notBreaching"
  actions_enabled     = true
  alarm_actions       = [aws_sns_topic.this.arn]
  ok_actions          = [aws_sns_topic.this.arn]

  dimensions = {
    LoadBalancer = local.balanceador
  }

  tags = {
    Name = "${local.nombre}-${each.key}"
  }
}

resource "aws_cloudwatch_metric_alarm" "servicios" {
  for_each = local.alarmas_servicios

  alarm_name          = "${local.nombre}-${each.key}"
  alarm_description   = each.value.descripcion
  namespace           = each.value.namespace
  metric_name         = each.value.metrica
  statistic           = each.value.estadistica
  comparison_operator = each.value.comparacion
  threshold           = each.value.umbral
  period              = 60
  evaluation_periods  = 5
  datapoints_to_alarm = 3
  treat_missing_data  = each.value.faltantes
  actions_enabled     = true
  alarm_actions       = [aws_sns_topic.this.arn]
  ok_actions          = [aws_sns_topic.this.arn]

  dimensions = {
    ClusterName = var.ecs_cluster_name
    ServiceName = each.value.servicio
  }

  tags = {
    Name = "${local.nombre}-${each.key}"
  }
}

# Un solo error o una sola invocación limitada ya avisa: estas Lambdas corren pocas veces y cada
# fallo es un trabajo que no se hizo.
resource "aws_cloudwatch_metric_alarm" "funciones" {
  for_each = local.alarmas_funciones

  alarm_name          = "${local.nombre}-${each.key}"
  alarm_description   = each.value.descripcion
  namespace           = "AWS/Lambda"
  metric_name         = each.value.metrica
  statistic           = "Sum"
  comparison_operator = "GreaterThanOrEqualToThreshold"
  threshold           = 1
  period              = 300
  evaluation_periods  = 1
  treat_missing_data  = "notBreaching"
  actions_enabled     = true
  alarm_actions       = [aws_sns_topic.this.arn]
  ok_actions          = [aws_sns_topic.this.arn]

  dimensions = {
    FunctionName = each.value.funcion
  }

  tags = {
    Name = "${local.nombre}-${each.key}"
  }
}

# Un mensaje en la cola de errores es una invocación que agotó sus reintentos y nadie la volverá a
# procesar sola.
resource "aws_cloudwatch_metric_alarm" "colas_errores" {
  for_each = var.funciones

  alarm_name          = "${local.nombre}-${each.key}-cola-errores"
  alarm_description   = "La cola de errores de ${each.value.lambda_function_name} tiene mensajes sin procesar."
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
    QueueName = element(split(":", each.value.cola_errores_arn), 5)
  }

  tags = {
    Name = "${local.nombre}-${each.key}-cola-errores"
  }
}