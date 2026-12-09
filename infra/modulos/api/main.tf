locals {
  nombre = "${var.proyecto}-${var.entorno}"
  # La API escucha en este puerto, igual que en Docker Compose.
  puerto     = 8080
  grupo_logs = "/${var.proyecto}/${var.entorno}/api"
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
      name                   = "api"
      image                  = var.imagen
      essential              = true
      readonlyRootFilesystem = true
      portMappings           = [{ containerPort = local.puerto, protocol = "tcp" }]
      # El puerto va al final para que ninguna variable del entorno lo cambie.
      environment = [for nombre, valor in merge(var.variables_entorno, { PUERTO = tostring(local.puerto) }) : { name = nombre, value = valor }]
      logConfiguration = {
        logDriver = "awslogs"
        options = {
          awslogs-group         = aws_cloudwatch_log_group.this.name
          awslogs-region        = data.aws_region.this.region
          awslogs-stream-prefix = "api"
        }
      }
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

  depends_on = [aws_lb_listener.this, aws_iam_role_policy.ejecucion, aws_ecs_cluster_capacity_providers.this]
}
