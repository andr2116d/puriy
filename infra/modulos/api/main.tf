locals {
  nombre = "${var.proyecto}-${var.entorno}"
  # La API escucha en este puerto, igual que en Docker Compose.
  puerto     = 8080
  grupo_logs = "/${var.proyecto}/${var.entorno}/api"

  # La API entra con su propio usuario, que solo lee y escribe filas; las migraciones, con el
  # administrador, el único que crea y cambia tablas.
  usuario_base_datos = "puriy_api"
  base_datos = {
    BASE_DATOS_HOST   = var.base_datos.host
    BASE_DATOS_PUERTO = tostring(var.base_datos.puerto)
    BASE_DATOS_NOMBRE = var.base_datos.nombre
    BASE_DATOS_TLS    = "true"
  }
  cache = var.cache == null ? {} : { CACHE_DIRECCION = "${var.cache.direccion}:${var.cache.puerto}" }
  logs = {
    logDriver = "awslogs"
    options = {
      awslogs-group         = local.grupo_logs
      awslogs-region        = data.aws_region.this.region
      awslogs-stream-prefix = "api"
    }
  }
}

data "aws_caller_identity" "this" {}

data "aws_region" "this" {}

resource "aws_ecs_cluster" "this" {
  #checkov:skip=CKV_AWS_224:nadie entra a los contenedores con ECS Exec, así que no hay sesiones que registrar ni cifrar
  name = local.nombre

  setting {
    name  = "containerInsights"
    value = "enabled"
  }

  tags = {
    Name = local.nombre
  }
}

resource "aws_ecs_cluster_capacity_providers" "this" {
  cluster_name       = aws_ecs_cluster.this.name
  capacity_providers = ["FARGATE", "FARGATE_SPOT"]
}

resource "aws_ecs_task_definition" "this" {
  family                   = "${local.nombre}-api"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = tostring(var.cpu)
  memory                   = tostring(var.memoria_mb)
  execution_role_arn       = aws_iam_role.ejecucion.arn
  task_role_arn            = aws_iam_role.tarea.arn
  skip_destroy             = true

  container_definitions = jsonencode([
    {
      name                   = "migraciones"
      image                  = var.imagen
      essential              = false
      entryPoint             = ["/migrar"]
      readonlyRootFilesystem = true
      environment            = [for nombre, valor in local.base_datos : { name = nombre, value = valor }]
      secrets = [
        { name = "BASE_DATOS_USUARIO", valueFrom = "${var.base_datos.secreto_administrador_arn}:username::" },
        { name = "BASE_DATOS_CONTRASENA", valueFrom = "${var.base_datos.secreto_administrador_arn}:password::" },
      ]
      logConfiguration = merge(local.logs, { options = merge(local.logs.options, { awslogs-stream-prefix = "migraciones" }) })
    },
    {
      name                   = "api"
      image                  = var.imagen
      essential              = true
      readonlyRootFilesystem = true
      portMappings           = [{ containerPort = local.puerto, protocol = "tcp" }]
      dependsOn              = [{ containerName = "migraciones", condition = "SUCCESS" }]
      # La base y el puerto van al final para que ninguna variable del entorno los cambie.
      environment      = [for nombre, valor in merge(var.variables_entorno, local.cache, local.base_datos, { BASE_DATOS_USUARIO = local.usuario_base_datos, PUERTO = tostring(local.puerto) }) : { name = nombre, value = valor }]
      secrets          = var.cache == null ? [] : [{ name = "CACHE_CONTRASENA", valueFrom = var.cache.secreto_arn }]
      logConfiguration = local.logs
    },
  ])

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "ARM64"
  }

  tags = {
    Name = "${local.nombre}-api"
  }
}

resource "aws_ecs_service" "this" {
  name                               = "${local.nombre}-api"
  cluster                            = aws_ecs_cluster.this.arn
  task_definition                    = aws_ecs_task_definition.this.arn
  desired_count                      = var.tareas
  platform_version                   = "LATEST"
  deployment_minimum_healthy_percent = 100
  deployment_maximum_percent         = 200
  health_check_grace_period_seconds  = 30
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

  load_balancer {
    target_group_arn = aws_lb_target_group.this.arn
    container_name   = "api"
    container_port   = local.puerto
  }

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  tags = {
    Name = "${local.nombre}-api"
  }

  # La cantidad de tareas la maneja el autoescalado; si Terraform la volviera a fijar, un despliegue
  # en pleno feriado bajaría las tareas que el autoescalado sumó.
  lifecycle {
    ignore_changes = [desired_count]
  }

  depends_on = [aws_lb_listener.this, aws_iam_role_policy.ejecucion, aws_iam_role_policy.tarea, aws_ecs_cluster_capacity_providers.this]
}
