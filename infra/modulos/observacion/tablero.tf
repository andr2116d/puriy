data "aws_region" "this" {}

locals {
  region = data.aws_region.this.region

  alarmas_arn = concat(
    [for alarma in values(aws_cloudwatch_metric_alarm.balanceador) : alarma.arn],
    [for alarma in values(aws_cloudwatch_metric_alarm.servicios) : alarma.arn],
    [for alarma in values(aws_cloudwatch_metric_alarm.funciones) : alarma.arn],
    [for alarma in values(aws_cloudwatch_metric_alarm.colas_errores) : alarma.arn],
    [aws_cloudwatch_metric_alarm.pagos_en_revision.arn, aws_cloudwatch_metric_alarm.ventas_fallidas.arn, aws_cloudwatch_metric_alarm.devolucion_pendiente.arn, aws_cloudwatch_metric_alarm.comprobantes_atrasados.arn, aws_cloudwatch_metric_alarm.panel_lento.arn],
    aws_cloudwatch_metric_alarm.pagos_atrasados[*].arn,
    aws_cloudwatch_metric_alarm.avisos_con_errores[*].arn,
  )

  metrica_del_panel = aws_cloudwatch_log_metric_filter.panel.metric_transformation[0]

  # El tablero tiene 24 columnas: arriba el estado de las alarmas, luego el balanceador (8 columnas
  # cada gráfico), los servicios de ECS y el panel del pasajero.
  graficos_fijos = [
    {
      type   = "alarm"
      x      = 0
      y      = 0
      width  = 24
      height = 4
      properties = {
        title  = "Estado de las alarmas"
        alarms = local.alarmas_arn
      }
    },
    {
      type   = "metric"
      x      = 0
      y      = 4
      width  = 8
      height = 6
      properties = {
        title  = "Errores 5xx del balanceador"
        region = local.region
        view   = "timeSeries"
        period = 60
        metrics = [
          ["AWS/ApplicationELB", "HTTPCode_Target_5XX_Count", "LoadBalancer", local.balanceador, { stat = "Sum", label = "De la API" }],
          ["AWS/ApplicationELB", "HTTPCode_ELB_5XX_Count", "LoadBalancer", local.balanceador, { stat = "Sum", label = "Del balanceador" }],
        ]
      }
    },
    {
      type   = "metric"
      x      = 8
      y      = 4
      width  = 8
      height = 6
      properties = {
        title  = "Tiempo de respuesta de la API (p95, segundos)"
        region = local.region
        view   = "timeSeries"
        period = 60
        metrics = [
          ["AWS/ApplicationELB", "TargetResponseTime", "LoadBalancer", local.balanceador, { stat = "p95", label = "p95" }],
        ]
      }
    },
    {
      type   = "metric"
      x      = 16
      y      = 4
      width  = 8
      height = 6
      properties = {
        title  = "Pedidos al balanceador"
        region = local.region
        view   = "timeSeries"
        period = 60
        metrics = [
          ["AWS/ApplicationELB", "RequestCount", "LoadBalancer", local.balanceador, { stat = "Sum", label = "Pedidos" }],
        ]
      }
    },
    {
      type   = "metric"
      x      = 0
      y      = 10
      width  = 8
      height = 6
      properties = {
        title  = "CPU y memoria de la API (%)"
        region = local.region
        view   = "timeSeries"
        period = 60
        metrics = [
          ["AWS/ECS", "CPUUtilization", "ClusterName", var.ecs_cluster_name, "ServiceName", var.ecs_service_name, { stat = "Average", label = "CPU" }],
          ["AWS/ECS", "MemoryUtilization", "ClusterName", var.ecs_cluster_name, "ServiceName", var.ecs_service_name, { stat = "Average", label = "Memoria" }],
        ]
      }
    },
    {
      type   = "metric"
      x      = 8
      y      = 10
      width  = 8
      height = 6
      properties = {
        title  = "CPU y memoria del trabajador (%)"
        region = local.region
        view   = "timeSeries"
        period = 60
        metrics = [
          ["AWS/ECS", "CPUUtilization", "ClusterName", var.ecs_cluster_name, "ServiceName", var.ecs_service_trabajador_name, { stat = "Average", label = "CPU" }],
          ["AWS/ECS", "MemoryUtilization", "ClusterName", var.ecs_cluster_name, "ServiceName", var.ecs_service_trabajador_name, { stat = "Average", label = "Memoria" }],
        ]
      }
    },
    {
      type   = "metric"
      x      = 16
      y      = 10
      width  = 8
      height = 6
      properties = {
        title  = "Tareas corriendo"
        region = local.region
        view   = "timeSeries"
        period = 60
        metrics = [
          ["ECS/ContainerInsights", "RunningTaskCount", "ClusterName", var.ecs_cluster_name, "ServiceName", var.ecs_service_name, { stat = "Minimum", label = "API" }],
          ["ECS/ContainerInsights", "RunningTaskCount", "ClusterName", var.ecs_cluster_name, "ServiceName", var.ecs_service_trabajador_name, { stat = "Minimum", label = "Trabajador" }],
        ]
      }
    },
    {
      type   = "metric"
      x      = 0
      y      = 16
      width  = 24
      height = 6
      properties = {
        title  = "Panel del pasajero: tiempo de respuesta (milisegundos) y veces que se abre"
        region = local.region
        view   = "timeSeries"
        period = 60
        metrics = [
          [local.metrica_del_panel.namespace, local.metrica_del_panel.name, { stat = "p50", label = "p50" }],
          [local.metrica_del_panel.namespace, local.metrica_del_panel.name, { stat = "p95", label = "p95" }],
          [local.metrica_del_panel.namespace, local.metrica_del_panel.name, { stat = "SampleCount", label = "Pedidos", yAxis = "right" }],
        ]
      }
    },
  ]

  # Una fila de 4 gráficos por cada Lambda, debajo de los fijos y en orden alfabético.
  graficos_lambda = flatten([
    for posicion, clave in sort(keys(var.funciones)) : [
      {
        type   = "metric"
        x      = 0
        y      = 22 + 6 * posicion
        width  = 6
        height = 6
        properties = {
          title  = "${clave}: errores e invocaciones limitadas"
          region = local.region
          view   = "timeSeries"
          period = 300
          metrics = [
            ["AWS/Lambda", "Errors", "FunctionName", var.funciones[clave].lambda_function_name, { stat = "Sum", label = "Errores" }],
            ["AWS/Lambda", "Throttles", "FunctionName", var.funciones[clave].lambda_function_name, { stat = "Sum", label = "Limitadas" }],
          ]
        }
      },
      {
        type   = "metric"
        x      = 6
        y      = 22 + 6 * posicion
        width  = 6
        height = 6
        properties = {
          title  = "${clave}: invocaciones"
          region = local.region
          view   = "timeSeries"
          period = 300
          metrics = [
            ["AWS/Lambda", "Invocations", "FunctionName", var.funciones[clave].lambda_function_name, { stat = "Sum", label = "Invocaciones" }],
          ]
        }
      },
      {
        type   = "metric"
        x      = 12
        y      = 22 + 6 * posicion
        width  = 6
        height = 6
        properties = {
          title  = "${clave}: duración (p95, milisegundos)"
          region = local.region
          view   = "timeSeries"
          period = 300
          metrics = [
            ["AWS/Lambda", "Duration", "FunctionName", var.funciones[clave].lambda_function_name, { stat = "p95", label = "p95" }],
          ]
        }
      },
      {
        type   = "metric"
        x      = 18
        y      = 22 + 6 * posicion
        width  = 6
        height = 6
        properties = {
          title  = "${clave}: cola de errores"
          region = local.region
          view   = "timeSeries"
          period = 300
          metrics = [
            ["AWS/SQS", "ApproximateNumberOfMessagesVisible", "QueueName", element(split(":", var.funciones[clave].cola_errores_arn), 5), { stat = "Maximum", label = "Mensajes sin procesar" }],
          ]
        }
      },
    ]
  ])
}

# Un solo tablero por entorno con todo lo que vigilan las alarmas. Cuesta unos 3 USD al mes y los
# tableros de CloudWatch no admiten etiquetas.
resource "aws_cloudwatch_dashboard" "this" {
  dashboard_name = "${local.nombre}-operacion"

  dashboard_body = jsonencode({
    widgets = concat(local.graficos_fijos, local.graficos_lambda)
  })
}