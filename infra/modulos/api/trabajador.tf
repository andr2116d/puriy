# El trabajador del núcleo publica en SNS los eventos que la API guarda junto con cada cambio. Corre
# con la misma imagen que la API, con otro programa, y comparte el grupo de seguridad de las tareas
# del núcleo: no escucha ningún puerto, así que la entrada desde el balanceador no le llega.
resource "aws_iam_role" "ejecucion_trabajador" {
  name               = "${local.nombre}-trabajador-ejecucion"
  description        = "Lo asume ECS para bajar la imagen del trabajador y escribir sus logs."
  assume_role_policy = data.aws_iam_policy_document.confianza_tareas.json

  tags = {
    Name = "${local.nombre}-trabajador-ejecucion"
  }
}

resource "aws_iam_role_policy" "ejecucion_trabajador" {
  name   = "bajar-imagen-y-escribir-logs"
  role   = aws_iam_role.ejecucion_trabajador.id
  policy = data.aws_iam_policy_document.bajar_imagen_y_escribir_logs.json
}

data "aws_iam_policy_document" "permisos_trabajador" {
  statement {
    sid       = "EntrarALaBaseComoPuriyApi"
    actions   = ["rds-db:connect"]
    resources = ["arn:aws:rds-db:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:dbuser:${var.base_datos.resource_id}/${local.usuario_base_datos}"]
  }

  dynamic "statement" {
    for_each = length(var.temas_eventos) > 0 ? [true] : []

    content {
      sid       = "PublicarEnLosTemasDelEntorno"
      actions   = ["sns:Publish"]
      resources = [for tema in values(var.temas_eventos) : tema.tema_arn]
    }
  }

  # Cada tema está cifrado con su propia llave; SNS la usa en nombre de quien publica.
  dynamic "statement" {
    for_each = length(var.temas_eventos) > 0 ? [true] : []

    content {
      sid       = "CifrarLosEventos"
      actions   = ["kms:Decrypt", "kms:GenerateDataKey"]
      resources = [for tema in values(var.temas_eventos) : tema.llave_arn]

      condition {
        test     = "StringEquals"
        variable = "kms:ViaService"
        values   = ["sns.${data.aws_region.this.region}.amazonaws.com"]
      }
    }
  }
}

resource "aws_iam_role" "trabajador" {
  name               = "${local.nombre}-trabajador-tarea"
  description        = "Lo asume el trabajador del núcleo para entrar a la base y publicar los eventos."
  assume_role_policy = data.aws_iam_policy_document.confianza_tareas.json

  tags = {
    Name = "${local.nombre}-trabajador-tarea"
  }
}

resource "aws_iam_role_policy" "trabajador" {
  name   = "entrar-a-la-base-y-publicar-eventos"
  role   = aws_iam_role.trabajador.id
  policy = data.aws_iam_policy_document.permisos_trabajador.json
}

resource "aws_ecs_task_definition" "trabajador" {
  family                   = "${local.nombre}-trabajador"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = "256"
  memory                   = "512"
  execution_role_arn       = aws_iam_role.ejecucion_trabajador.arn
  task_role_arn            = aws_iam_role.trabajador.arn
  skip_destroy             = true

  container_definitions = jsonencode([
    {
      name                   = "trabajador"
      image                  = var.imagen
      essential              = true
      entryPoint             = ["/trabajador"]
      readonlyRootFilesystem = true
      environment = [for nombre, valor in merge(local.base_datos, {
        BASE_DATOS_USUARIO = local.usuario_base_datos
        TEMAS_EVENTOS      = jsonencode({ for clase, tema in var.temas_eventos : clase => tema.tema_arn })
      }) : { name = nombre, value = valor }]
      logConfiguration = merge(local.logs, { options = merge(local.logs.options, { awslogs-stream-prefix = "trabajador" }) })
    },
  ])

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "ARM64"
  }

  tags = {
    Name = "${local.nombre}-trabajador"
  }
}

# Al desplegar, la tarea nueva arranca antes de detener la vieja. Las dos no publican a la vez,
# porque la base deja tomar los pendientes a una sola.
resource "aws_ecs_service" "trabajador" {
  name                               = "${local.nombre}-trabajador"
  cluster                            = aws_ecs_cluster.this.arn
  task_definition                    = aws_ecs_task_definition.trabajador.arn
  desired_count                      = 1
  platform_version                   = "LATEST"
  deployment_minimum_healthy_percent = 100
  deployment_maximum_percent         = 200
  enable_ecs_managed_tags            = true
  propagate_tags                     = "SERVICE"
  wait_for_steady_state              = true
  # Cambiar entre Spot y Fargate normal en un servicio que ya existe exige un despliegue nuevo.
  force_new_deployment = true

  capacity_provider_strategy {
    capacity_provider = var.spot_habilitado ? "FARGATE_SPOT" : "FARGATE"
    weight            = 1
  }

  network_configuration {
    subnets          = var.subred_ids
    security_groups  = [aws_security_group.tareas.id]
    assign_public_ip = false
  }

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  tags = {
    Name = "${local.nombre}-trabajador"
  }

  # El servicio de la API corre las migraciones antes de quedar estable; así el trabajador arranca
  # con la tabla de eventos ya creada.
  depends_on = [aws_ecs_service.this, aws_iam_role_policy.ejecucion_trabajador, aws_iam_role_policy.trabajador]
}
