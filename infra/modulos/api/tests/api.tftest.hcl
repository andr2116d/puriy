# Con el provider simulado, apply no crea nada en AWS: solo inventa los ID para poder compararlos.
mock_provider "aws" {
  # El simulador inventa texto al azar como JSON de las políticas; el provider exige un JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  mock_data "aws_caller_identity" {
    defaults = {
      account_id = "123456789012"
    }
  }

  mock_data "aws_region" {
    defaults = {
      region = "sa-east-1"
    }
  }

  # El provider revisa que estos atributos sean ARN de verdad.
  mock_resource "aws_lb" {
    defaults = {
      arn = "arn:aws:elasticloadbalancing:sa-east-1:123456789012:loadbalancer/app/puriy-project-dev-api/0123456789abcdef"
    }
  }

  mock_resource "aws_lb_target_group" {
    defaults = {
      arn = "arn:aws:elasticloadbalancing:sa-east-1:123456789012:targetgroup/puriy-project-dev-api/0123456789abcdef"
    }
  }

  mock_resource "aws_acm_certificate" {
    defaults = {
      arn = "arn:aws:acm:sa-east-1:123456789012:certificate/00000000-0000-0000-0000-000000000000"
      domain_validation_options = [
        {
          domain_name           = "api.dev.puriy.andr2116d.online"
          resource_record_name  = "_abc.api.dev.puriy.andr2116d.online."
          resource_record_type  = "CNAME"
          resource_record_value = "_xyz.acm-validations.aws."
        },
      ]
    }
  }

  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_cloudwatch_log_group" {
    defaults = {
      arn = "arn:aws:logs:sa-east-1:123456789012:log-group:/puriy-project/dev/api"
    }
  }

  mock_resource "aws_iam_role" {
    defaults = {
      arn = "arn:aws:iam::123456789012:role/puriy-project-dev-api"
    }
  }

  mock_resource "aws_ecs_cluster" {
    defaults = {
      arn = "arn:aws:ecs:sa-east-1:123456789012:cluster/puriy-project-dev"
    }
  }

  mock_resource "aws_ecs_task_definition" {
    defaults = {
      arn = "arn:aws:ecs:sa-east-1:123456789012:task-definition/puriy-project-dev-api:1"
    }
  }

  mock_data "aws_ec2_managed_prefix_list" {
    defaults = {
      id = "pl-6aa54003"
    }
  }

  mock_resource "aws_acm_certificate_validation" {
    defaults = {
      certificate_arn = "arn:aws:acm:sa-east-1:123456789012:certificate/00000000-0000-0000-0000-000000000000"
    }
  }
}

variables {
  proyecto                      = "puriy-project"
  entorno                       = "dev"
  vpc_id                        = "vpc-0123456789abcdef0"
  subred_ids                    = ["subnet-0123456789abcdef0", "subnet-0fedcba9876543210"]
  dominio                       = "api.dev.puriy.andr2116d.online"
  zona_id                       = "Z0123456789ABCDEFGHIJ"
  proteccion_borrado_habilitada = false
  vpc_cidr_block                = "10.10.0.0/16"
  imagen                        = "123456789012.dkr.ecr.sa-east-1.amazonaws.com/puriy-project-api:3f2a1b9c"
  repositorio_imagen_arn        = "arn:aws:ecr:sa-east-1:123456789012:repository/puriy-project-api"
  cpu                           = 256
  memoria_mb                    = 512
  tareas                        = 1
  retencion_logs_dias           = 30
  spot_habilitado               = true
  salida_internet_habilitada    = false
  variables_entorno = {
    COGNITO_EMISOR_PASAJEROS = "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Prueba123"
  }
  base_datos = {
    host                      = "puriy-project-dev.abc.sa-east-1.rds.amazonaws.com"
    puerto                    = 5432
    nombre                    = "puriy"
    resource_id               = "db-ABCDEFGHIJKLMNOP"
    grupo_seguridad_id        = "sg-0basedatos0000000"
    secreto_administrador_arn = "arn:aws:secretsmanager:sa-east-1:123456789012:secret:rds!db-abc-123456"
    llave_arn                 = "arn:aws:kms:sa-east-1:123456789012:key/11111111-1111-1111-1111-111111111111"
  }
}

run "el_balanceador_es_interno_y_solo_habla_https" {
  command = apply

  assert {
    condition     = aws_lb.this.internal && aws_lb.this.load_balancer_type == "application"
    error_message = "El balanceador debe ser interno: solo CloudFront llega a él por la red de AWS, sin IP pública."
  }

  assert {
    condition     = toset(aws_lb.this.subnets) == toset(var.subred_ids) && aws_lb.this.drop_invalid_header_fields
    error_message = "El balanceador debe quedar en las subredes privadas y descartar las cabeceras mal formadas."
  }

  assert {
    condition     = aws_lb_listener.this.port == 443 && aws_lb_listener.this.protocol == "HTTPS" && startswith(aws_lb_listener.this.ssl_policy, "ELBSecurityPolicy-TLS13-1-2")
    error_message = "El balanceador solo debe escuchar HTTPS, con TLS 1.2 o 1.3."
  }

  assert {
    condition     = aws_lb_listener.this.certificate_arn == aws_acm_certificate_validation.this.certificate_arn
    error_message = "El balanceador debe usar el certificado ya validado."
  }
}

run "el_certificado_se_valida_en_la_zona_de_puriy" {
  command = apply

  assert {
    condition     = aws_acm_certificate.this.domain_name == "api.dev.puriy.andr2116d.online" && aws_acm_certificate.this.validation_method == "DNS"
    error_message = "El certificado debe ser del nombre con el que CloudFront llama al balanceador, validado por DNS."
  }

  assert {
    condition     = aws_route53_record.validacion.zone_id == "Z0123456789ABCDEFGHIJ" && aws_route53_record.validacion.type == "CNAME"
    error_message = "La validación debe crear su registro en la zona de Puriy."
  }
}

run "la_salud_se_revisa_en_la_ruta_de_la_api" {
  command = apply

  assert {
    condition     = aws_lb_target_group.this.target_type == "ip" && aws_lb_target_group.this.port == 8080 && aws_lb_target_group.this.protocol == "HTTP"
    error_message = "El balanceador debe mandar el tráfico a la IP de cada tarea, en el puerto de la API."
  }

  assert {
    condition     = one(aws_lb_target_group.this.health_check).path == "/api/salud" && one(aws_lb_target_group.this.health_check).matcher == "200"
    error_message = "Una tarea solo debe recibir tráfico si /api/salud responde 200."
  }
}

run "sin_grupos_permitidos_nadie_llega_al_balanceador" {
  command = apply

  assert {
    condition     = length(aws_vpc_security_group_ingress_rule.balanceador) == 0
    error_message = "Mientras no haya grupos permitidos, el balanceador no debe aceptar ninguna conexión."
  }
}

run "solo_los_grupos_permitidos_llegan_al_balanceador" {
  command = apply

  variables {
    grupos_permitidos_ids = { cloudfront = "sg-0123456789abcdef0" }
  }

  assert {
    condition = alltrue([
      for regla in aws_vpc_security_group_ingress_rule.balanceador :
      regla.from_port == 443 && regla.to_port == 443 && regla.referenced_security_group_id == "sg-0123456789abcdef0"
    ]) && length(aws_vpc_security_group_ingress_rule.balanceador) == 1
    error_message = "El balanceador solo debe aceptar HTTPS desde los grupos permitidos, como el de CloudFront."
  }
}

run "prod_no_deja_borrar_el_balanceador" {
  command = plan

  variables {
    entorno                       = "prod"
    dominio                       = "api.puriy.andr2116d.online"
    proteccion_borrado_habilitada = true
  }

  assert {
    condition     = aws_lb.this.enable_deletion_protection
    error_message = "En prod el balanceador no se debe poder borrar por error."
  }
}

run "rechaza_un_entorno_desconocido" {
  command = plan

  variables {
    entorno = "local"
  }

  expect_failures = [var.entorno]
}

run "rechaza_una_sola_subred" {
  command = plan

  variables {
    subred_ids = ["subnet-0123456789abcdef0"]
  }

  expect_failures = [var.subred_ids]
}

run "rechaza_un_dominio_fuera_de_puriy" {
  command = plan

  variables {
    dominio = "api.otro-dominio.com"
  }

  expect_failures = [var.dominio]
}

run "la_api_corre_en_fargate_arm_sin_ip_publica" {
  command = apply

  assert {
    condition     = one(aws_ecs_service.this.capacity_provider_strategy).capacity_provider == "FARGATE_SPOT" && aws_ecs_service.this.platform_version == "LATEST"
    error_message = "Con Spot habilitado, la API debe correr en Fargate Spot, que cuesta mucho menos y sirve para dev y qa."
  }

  assert {
    condition     = toset(aws_ecs_cluster_capacity_providers.this.capacity_providers) == toset(["FARGATE", "FARGATE_SPOT"])
    error_message = "El clúster debe ofrecer Fargate y Fargate Spot, así cada entorno elige."
  }

  assert {
    condition = (
      one(aws_ecs_service.this.network_configuration).assign_public_ip == false
      && toset(one(aws_ecs_service.this.network_configuration).subnets) == toset(var.subred_ids)
      && one(aws_ecs_service.this.network_configuration).security_groups == toset([aws_security_group.tareas.id])
    )
    error_message = "Las tareas deben quedar en las subredes privadas, sin IP pública y con su propio grupo de seguridad."
  }

  assert {
    condition     = one(aws_ecs_task_definition.this.runtime_platform).cpu_architecture == "ARM64" && aws_ecs_task_definition.this.network_mode == "awsvpc"
    error_message = "La tarea debe correr en ARM, que cuesta menos, con su propia interfaz de red."
  }

  assert {
    condition     = aws_ecs_task_definition.this.cpu == "256" && aws_ecs_task_definition.this.memory == "512" && aws_ecs_service.this.desired_count == 1
    error_message = "El tamaño y la cantidad de tareas deben salir de las variables del entorno."
  }

  assert {
    condition     = one(aws_ecs_service.this.load_balancer).target_group_arn == aws_lb_target_group.this.arn && one(aws_ecs_service.this.load_balancer).container_port == 8080
    error_message = "El servicio debe registrar sus tareas en el balanceador, en el puerto de la API."
  }
}

run "el_contenedor_corre_con_el_disco_de_solo_lectura" {
  command = apply

  assert {
    condition     = one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "api"]).readonlyRootFilesystem && one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "api"]).image == var.imagen
    error_message = "El contenedor debe usar la imagen pedida y no poder escribir en su disco, así nadie deja nada guardado en él."
  }

  assert {
    condition = (
      contains(one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "api"]).environment, { name = "PUERTO", value = "8080" })
      && contains(one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "api"]).environment, { name = "COGNITO_EMISOR_PASAJEROS", value = "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Prueba123" })
    )
    error_message = "El contenedor debe recibir el puerto y las variables del entorno."
  }

  assert {
    condition     = one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "api"]).logConfiguration.options["awslogs-group"] == aws_cloudwatch_log_group.this.name
    error_message = "El contenedor debe escribir sus logs en el grupo de la API."
  }
}

run "un_despliegue_que_falla_vuelve_solo_a_la_version_anterior" {
  command = apply

  assert {
    condition     = one(aws_ecs_service.this.deployment_circuit_breaker).enable && one(aws_ecs_service.this.deployment_circuit_breaker).rollback
    error_message = "Si las tareas nuevas no pasan la revisión de salud, ECS debe volver solo a la versión anterior."
  }

  assert {
    condition     = aws_ecs_task_definition.this.skip_destroy
    error_message = "Cada versión nueva debe dejar la anterior sin borrar: así se puede volver a ella, y el pipeline no necesita permiso para borrar tareas de toda la cuenta."
  }

  assert {
    condition     = aws_ecs_service.this.wait_for_steady_state && aws_ecs_service.this.deployment_minimum_healthy_percent == 100
    error_message = "El despliegue debe esperar a que las tareas nuevas estén sanas, sin bajar las viejas antes."
  }
}

run "la_ejecucion_y_la_tarea_tienen_roles_separados" {
  command = apply

  assert {
    condition     = aws_ecs_task_definition.this.execution_role_arn == aws_iam_role.ejecucion.arn && aws_ecs_task_definition.this.task_role_arn == aws_iam_role.tarea.arn
    error_message = "Bajar la imagen y escribir logs debe ir en un rol, y lo que hace la API en otro."
  }

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.confianza_tareas.statement :
      anytrue([for principal in declaracion.principals : principal.identifiers == toset(["ecs-tasks.amazonaws.com"])])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:SourceAccount" && condicion.values == tolist(["123456789012"])])
    ])
    error_message = "Los roles solo los debe poder asumir ECS de esta cuenta."
  }

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.permisos_ejecucion.statement :
      declaracion.resources == toset(["*"]) ? declaracion.actions == toset(["ecr:GetAuthorizationToken"]) : alltrue([for recurso in declaracion.resources : contains([var.repositorio_imagen_arn, "${aws_cloudwatch_log_group.this.arn}:*", var.base_datos.secreto_administrador_arn, var.base_datos.llave_arn], recurso)])
    ])
    error_message = "El rol de ejecución solo debe bajar la imagen de su repositorio, escribir en el grupo de logs de la API y leer el secreto del administrador de su base."
  }
}

run "los_logs_quedan_cifrados_en_la_ruta_del_entorno" {
  command = apply

  assert {
    condition     = aws_cloudwatch_log_group.this.name == "/puriy-project/dev/api" && aws_cloudwatch_log_group.this.kms_key_id == aws_kms_key.this.arn
    error_message = "Los logs deben ir cifrados en /puriy-project/dev/api, la ruta que el pipeline ya puede crear."
  }

  assert {
    condition     = aws_cloudwatch_log_group.this.retention_in_days == 30 && aws_kms_key.this.enable_key_rotation
    error_message = "Los logs deben guardarse los días pedidos, con una llave que rota sola."
  }
}

run "las_tareas_solo_aceptan_al_balanceador_y_solo_salen_por_https" {
  command = apply

  assert {
    condition     = aws_vpc_security_group_ingress_rule.tareas.referenced_security_group_id == aws_security_group.balanceador.id && aws_vpc_security_group_ingress_rule.tareas.from_port == 8080
    error_message = "Las tareas solo deben aceptar al balanceador, en el puerto de la API."
  }

  assert {
    condition     = aws_vpc_security_group_egress_rule.balanceador.referenced_security_group_id == aws_security_group.tareas.id && aws_vpc_security_group_egress_rule.balanceador.from_port == 8080
    error_message = "El balanceador solo debe poder hablar con las tareas."
  }

  assert {
    condition = (
      aws_vpc_security_group_egress_rule.https.cidr_ipv4 == "10.10.0.0/16" && aws_vpc_security_group_egress_rule.https.from_port == 443
      && aws_vpc_security_group_egress_rule.s3[0].prefix_list_id == "pl-6aa54003" && aws_vpc_security_group_egress_rule.s3[0].from_port == 443
    )
    error_message = "Sin salida a internet, las tareas solo deben salir por HTTPS a los endpoints de la VPC y a S3, de donde ECR baja las capas de la imagen."
  }
}

run "con_salida_a_internet_las_tareas_solo_salen_por_https" {
  command = apply

  variables {
    salida_internet_habilitada = true
  }

  assert {
    condition     = aws_vpc_security_group_egress_rule.https.cidr_ipv4 == "0.0.0.0/0" && aws_vpc_security_group_egress_rule.https.from_port == 443 && aws_vpc_security_group_egress_rule.https.to_port == 443
    error_message = "Con salida a internet, las tareas deben poder llegar por HTTPS a Cognito y a la pasarela de pago, y a nada más que HTTPS."
  }

  assert {
    condition     = length(aws_vpc_security_group_egress_rule.s3) == 0
    error_message = "Con salida por HTTPS a todo, la regla aparte para S3 sobra."
  }
}

run "prod_corre_mas_tareas_y_mas_grandes" {
  command = plan

  variables {
    entorno         = "prod"
    dominio         = "api.puriy.andr2116d.online"
    cpu             = 4096
    memoria_mb      = 30720
    tareas          = 2
    spot_habilitado = false
  }

  assert {
    condition     = one(aws_ecs_service.this.capacity_provider_strategy).capacity_provider == "FARGATE"
    error_message = "Sin Spot, la API debe correr en Fargate normal, que AWS no corta: es lo que usa prod."
  }

  assert {
    condition     = aws_ecs_task_definition.this.cpu == "4096" && aws_ecs_task_definition.this.memory == "30720" && aws_appautoscaling_target.this.min_capacity == 2
    error_message = "Prod debe aceptar el tamaño más grande de Fargate y una tarea por zona."
  }
}

run "acepta_la_memoria_maxima_de_la_tarea_mas_chica" {
  command = plan

  variables {
    memoria_mb = 2048
  }

  assert {
    condition     = aws_ecs_task_definition.this.memory == "2048"
    error_message = "Con 256 de CPU, Fargate acepta hasta 2048 MB."
  }
}

run "rechaza_una_cpu_que_fargate_no_ofrece" {
  command = plan

  variables {
    cpu = 300
  }

  expect_failures = [var.cpu]
}

run "rechaza_una_memoria_que_no_va_con_la_cpu" {
  command = plan

  variables {
    memoria_mb = 4096
  }

  expect_failures = [var.memoria_mb]
}

run "rechaza_un_servicio_sin_tareas" {
  command = plan

  variables {
    tareas = 0
  }

  expect_failures = [var.tareas]
}

run "rechaza_una_imagen_sin_etiqueta_fija" {
  command = plan

  variables {
    imagen = "123456789012.dkr.ecr.sa-east-1.amazonaws.com/puriy-project-api:latest"
  }

  expect_failures = [var.imagen]
}

run "rechaza_una_retencion_que_cloudwatch_no_acepta" {
  command = plan

  variables {
    retencion_logs_dias = 45
  }

  expect_failures = [var.retencion_logs_dias]
}

run "entrega_lo_que_necesitan_cloudfront_la_base_y_el_autoescalado" {
  command = apply

  assert {
    condition     = output.ecs_cluster_name == aws_ecs_cluster.this.name && output.ecs_service_name == aws_ecs_service.this.name
    error_message = "Las salidas deben dar el clúster y el servicio, que el autoescalado necesita."
  }

  assert {
    condition     = output.grupo_seguridad_tareas_id == aws_security_group.tareas.id && output.rol_tarea_name == aws_iam_role.tarea.name
    error_message = "Las salidas deben dar el grupo de las tareas, para abrirles la base, y su rol, para darles permisos."
  }

  assert {
    condition     = output.balanceador_arn == aws_lb.this.arn && output.certificado_domain_name == "api.dev.puriy.andr2116d.online"
    error_message = "Las salidas deben dar el balanceador y el nombre de su certificado, que CloudFront necesita para llegar a él."
  }
}

run "la_api_entra_a_la_base_con_su_usuario_por_iam" {
  command = apply

  assert {
    condition = alltrue([
      for variable in [
        { name = "BASE_DATOS_HOST", value = "puriy-project-dev.abc.sa-east-1.rds.amazonaws.com" },
        { name = "BASE_DATOS_PUERTO", value = "5432" },
        { name = "BASE_DATOS_NOMBRE", value = "puriy" },
        { name = "BASE_DATOS_USUARIO", value = "puriy_api" },
        { name = "BASE_DATOS_TLS", value = "true" },
      ] : contains(one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "api"]).environment, variable)
    ])
    error_message = "La API debe entrar a la base como puriy_api, por TLS."
  }

  assert {
    condition     = !anytrue([for variable in one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "api"]).environment : variable.name == "BASE_DATOS_CONTRASENA"]) && try(length(one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "api"]).secrets), 0) == 0
    error_message = "La API no debe recibir ninguna contraseña: entra con un token de IAM."
  }

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.permisos_tarea.statement :
      declaracion.actions == toset(["rds-db:connect"]) && declaracion.resources == toset(["arn:aws:rds-db:sa-east-1:123456789012:dbuser:db-ABCDEFGHIJKLMNOP/puriy_api"])
    ])
    error_message = "El rol de la API solo debe poder entrar a su base como puriy_api."
  }

  assert {
    condition     = aws_vpc_security_group_egress_rule.base_datos.referenced_security_group_id == "sg-0basedatos0000000" && aws_vpc_security_group_egress_rule.base_datos.from_port == 5432 && aws_vpc_security_group_egress_rule.base_datos.to_port == 5432
    error_message = "Las tareas deben poder llegar a la base solo por el puerto de PostgreSQL."
  }
}

run "las_migraciones_corren_antes_que_la_api_con_el_administrador" {
  command = apply

  assert {
    condition = (
      one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "migraciones"]).essential == false
      && one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "migraciones"]).entryPoint == ["/migrar"]
      && one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "migraciones"]).image == var.imagen
      && one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "migraciones"]).readonlyRootFilesystem
    )
    error_message = "Las migraciones deben correr con el programa migrar de la misma imagen, sin poder escribir en su disco, y terminar sin detener la tarea."
  }

  assert {
    condition     = contains(one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "api"]).dependsOn, { containerName = "migraciones", condition = "SUCCESS" })
    error_message = "La API solo debe arrancar si las migraciones terminaron bien."
  }

  assert {
    condition = toset(one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "migraciones"]).secrets) == toset([
      { name = "BASE_DATOS_USUARIO", valueFrom = "arn:aws:secretsmanager:sa-east-1:123456789012:secret:rds!db-abc-123456:username::" },
      { name = "BASE_DATOS_CONTRASENA", valueFrom = "arn:aws:secretsmanager:sa-east-1:123456789012:secret:rds!db-abc-123456:password::" },
    ])
    error_message = "Las migraciones deben entrar con el usuario y la contraseña del administrador, leídos del secreto que crea RDS."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.permisos_ejecucion.statement :
      declaracion.actions == toset(["secretsmanager:GetSecretValue"]) && declaracion.resources == toset(["arn:aws:secretsmanager:sa-east-1:123456789012:secret:rds!db-abc-123456"])
    ])
    error_message = "Solo el rol de ejecución debe poder leer el secreto del administrador, para dárselo al contenedor de migraciones."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.permisos_ejecucion.statement :
      declaracion.actions == toset(["kms:Decrypt"]) && declaracion.resources == toset(["arn:aws:kms:sa-east-1:123456789012:key/11111111-1111-1111-1111-111111111111"])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "kms:ViaService" && condicion.values == tolist(["secretsmanager.sa-east-1.amazonaws.com"])])
    ])
    error_message = "La llave del secreto solo se debe poder usar a través de Secrets Manager."
  }
}

run "el_trabajador_corre_con_la_misma_imagen_y_otro_programa" {
  command = apply

  assert {
    condition = (
      one(jsondecode(aws_ecs_task_definition.trabajador.container_definitions)).image == var.imagen
      && one(jsondecode(aws_ecs_task_definition.trabajador.container_definitions)).entryPoint == ["/trabajador"]
      && one(jsondecode(aws_ecs_task_definition.trabajador.container_definitions)).readonlyRootFilesystem
      && aws_ecs_task_definition.trabajador.runtime_platform[0].cpu_architecture == "ARM64"
    )
    error_message = "El trabajador debe correr el programa trabajador de la misma imagen, en ARM y sin poder escribir en su disco."
  }

  assert {
    condition = alltrue([
      for variable in [
        { name = "BASE_DATOS_HOST", value = "puriy-project-dev.abc.sa-east-1.rds.amazonaws.com" },
        { name = "BASE_DATOS_USUARIO", value = "puriy_api" },
        { name = "BASE_DATOS_TLS", value = "true" },
        { name = "TEMAS_EVENTOS", value = "{}" },
      ] : contains(one(jsondecode(aws_ecs_task_definition.trabajador.container_definitions)).environment, variable)
    ]) && try(length(one(jsondecode(aws_ecs_task_definition.trabajador.container_definitions)).secrets), 0) == 0
    error_message = "El trabajador debe entrar a la base como puriy_api por TLS, sin ninguna contraseña, y arrancar aunque el entorno no tenga temas."
  }

  assert {
    condition = (
      aws_ecs_service.trabajador.desired_count == 1
      && length(aws_ecs_service.trabajador.load_balancer) == 0
      && one(aws_ecs_service.trabajador.capacity_provider_strategy).capacity_provider == "FARGATE_SPOT"
      && aws_ecs_service.trabajador.network_configuration[0].assign_public_ip == false
      && aws_ecs_service.trabajador.deployment_circuit_breaker[0].rollback
    )
    error_message = "El trabajador debe ser una sola tarea privada, sin balanceador, en Spot fuera de prod y con vuelta atrás si un despliegue falla."
  }

  assert {
    condition     = aws_ecs_service.trabajador.deployment_minimum_healthy_percent == 100 && aws_ecs_service.trabajador.deployment_maximum_percent == 200
    error_message = "Al desplegar, la tarea nueva debe arrancar antes de detener la vieja; el candado de la base evita que publiquen las dos."
  }
}

run "el_trabajador_tiene_sus_propios_roles_y_solo_publica_en_los_temas_del_entorno" {
  command = apply

  variables {
    temas_eventos = {
      ventas = {
        tema_arn  = "arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-ventas.fifo"
        llave_arn = "arn:aws:kms:sa-east-1:123456789012:key/22222222-2222-2222-2222-222222222222"
      }
    }
  }

  assert {
    condition     = aws_iam_role.trabajador.name != aws_iam_role.tarea.name && aws_iam_role.ejecucion_trabajador.name != aws_iam_role.ejecucion.name
    error_message = "El trabajador debe tener su propio rol de tarea y de ejecución, separados de los de la API."
  }

  assert {
    condition = !anytrue(flatten([
      for declaracion in data.aws_iam_policy_document.bajar_imagen_y_escribir_logs.statement : [
        for accion in declaracion.actions : startswith(accion, "secretsmanager:") || startswith(accion, "kms:")
      ]
    ])) && aws_iam_role_policy.ejecucion_trabajador.role == aws_iam_role.ejecucion_trabajador.id
    error_message = "La ejecución del trabajador solo debe bajar la imagen y escribir logs, sin poder leer el secreto del administrador de la base."
  }

  assert {
    condition     = contains(one(jsondecode(aws_ecs_task_definition.trabajador.container_definitions)).environment, { name = "TEMAS_EVENTOS", value = jsonencode({ ventas = "arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-ventas.fifo" }) })
    error_message = "El trabajador debe recibir el ARN del tema de cada clase de evento."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.permisos_trabajador.statement :
      declaracion.actions == toset(["sns:Publish"]) && declaracion.resources == toset(["arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-ventas.fifo"])
    ])
    error_message = "El trabajador solo debe publicar en los temas de su entorno."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.permisos_trabajador.statement :
      declaracion.actions == toset(["kms:Decrypt", "kms:GenerateDataKey"]) && declaracion.resources == toset(["arn:aws:kms:sa-east-1:123456789012:key/22222222-2222-2222-2222-222222222222"])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "kms:ViaService" && condicion.values == tolist(["sns.sa-east-1.amazonaws.com"])])
    ])
    error_message = "La llave de cada tema solo se debe usar a través de SNS."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.permisos_trabajador.statement :
      declaracion.actions == toset(["rds-db:connect"]) && declaracion.resources == toset(["arn:aws:rds-db:sa-east-1:123456789012:dbuser:db-ABCDEFGHIJKLMNOP/puriy_api"])
    ])
    error_message = "El trabajador debe entrar a la base como puriy_api por IAM."
  }
}

run "sin_temas_el_trabajador_no_puede_publicar_en_ningun_lado" {
  command = apply

  assert {
    condition     = !anytrue(flatten([for declaracion in data.aws_iam_policy_document.permisos_trabajador.statement : [for accion in declaracion.actions : startswith(accion, "sns:") || startswith(accion, "kms:")]]))
    error_message = "Sin temas, el rol del trabajador no debe tener permisos de SNS ni de KMS."
  }
}

run "rechaza_un_tema_que_no_es_fifo" {
  command = plan

  variables {
    temas_eventos = {
      ventas = {
        tema_arn  = "arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-ventas"
        llave_arn = "arn:aws:kms:sa-east-1:123456789012:key/22222222-2222-2222-2222-222222222222"
      }
    }
  }

  expect_failures = [var.temas_eventos]
}

run "sin_maximo_corre_siempre_la_misma_cantidad_de_tareas" {
  command = apply

  assert {
    condition     = aws_appautoscaling_target.this.min_capacity == 1 && aws_appautoscaling_target.this.max_capacity == 1
    error_message = "Sin un máximo, el servicio debe quedarse en la cantidad de tareas del entorno."
  }

  assert {
    condition     = length(aws_appautoscaling_policy.cpu) == 0
    error_message = "Sin un máximo no hay a dónde escalar, así que no debe haber política."
  }
}

run "escala_de_2_a_8_tareas_segun_la_cpu" {
  command = apply

  variables {
    tareas         = 2
    tareas_maximas = 8
  }

  assert {
    condition     = aws_appautoscaling_target.this.min_capacity == 2 && aws_appautoscaling_target.this.max_capacity == 8
    error_message = "El servicio debe correr entre 2 y 8 tareas."
  }

  assert {
    condition = (
      aws_appautoscaling_target.this.service_namespace == "ecs"
      && aws_appautoscaling_target.this.scalable_dimension == "ecs:service:DesiredCount"
      && aws_appautoscaling_target.this.resource_id == "service/${aws_ecs_cluster.this.name}/${aws_ecs_service.this.name}"
    )
    error_message = "El autoescalado debe cambiar la cantidad de tareas del servicio de la API."
  }

  assert {
    condition = (
      one(aws_appautoscaling_policy.cpu).policy_type == "TargetTrackingScaling"
      && one(one(aws_appautoscaling_policy.cpu).target_tracking_scaling_policy_configuration).target_value == 60
      && one(one(one(aws_appautoscaling_policy.cpu).target_tracking_scaling_policy_configuration).predefined_metric_specification).predefined_metric_type == "ECSServiceAverageCPUUtilization"
    )
    error_message = "Debe sumar tareas cuando la CPU promedio pasa del 60 %."
  }
}

run "rechaza_un_maximo_menor_que_las_tareas" {
  command = plan

  variables {
    tareas         = 2
    tareas_maximas = 1
  }

  expect_failures = [var.tareas_maximas]
}

run "sin_cache_la_api_no_sale_hacia_valkey" {
  command = apply

  assert {
    condition     = length(aws_vpc_security_group_egress_rule.cache) == 0 && !anytrue([for variable in one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "api"]).environment : variable.name == "CACHE_DIRECCION"])
    error_message = "Sin caché, la API debe buscar directo en la base y no abrir salida hacia Valkey."
  }
}

run "con_cache_la_api_llega_a_valkey_con_su_contrasena" {
  command = apply

  variables {
    cache = {
      direccion          = "master.puriy-project-dev-cache.abc.sae1.cache.amazonaws.com"
      puerto             = 6379
      secreto_arn        = "arn:aws:secretsmanager:sa-east-1:123456789012:secret:puriy-project-dev-cache-AbCdEf"
      llave_arn          = "arn:aws:kms:sa-east-1:123456789012:key/22222222-2222-2222-2222-222222222222"
      grupo_seguridad_id = "sg-0cache00000000000"
    }
  }

  assert {
    condition     = contains(one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "api"]).environment, { name = "CACHE_DIRECCION", value = "master.puriy-project-dev-cache.abc.sae1.cache.amazonaws.com:6379" })
    error_message = "La API debe recibir la dirección y el puerto de Valkey."
  }

  assert {
    condition = one([for contenedor in jsondecode(aws_ecs_task_definition.this.container_definitions) : contenedor if contenedor.name == "api"]).secrets == [
      { name = "CACHE_CONTRASENA", valueFrom = "arn:aws:secretsmanager:sa-east-1:123456789012:secret:puriy-project-dev-cache-AbCdEf" },
    ]
    error_message = "La API debe recibir solo la contraseña de Valkey, leída de su secreto al arrancar."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.permisos_ejecucion.statement :
      declaracion.actions == toset(["secretsmanager:GetSecretValue"]) && declaracion.resources == toset(["arn:aws:secretsmanager:sa-east-1:123456789012:secret:puriy-project-dev-cache-AbCdEf"])
    ])
    error_message = "El rol de ejecución debe poder leer el secreto de la caché para dárselo a la API."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.permisos_ejecucion.statement :
      declaracion.actions == toset(["kms:Decrypt"]) && declaracion.resources == toset(["arn:aws:kms:sa-east-1:123456789012:key/22222222-2222-2222-2222-222222222222"])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "kms:ViaService" && condicion.values == tolist(["secretsmanager.sa-east-1.amazonaws.com"])])
    ])
    error_message = "La llave de la caché solo se debe poder usar a través de Secrets Manager."
  }

  assert {
    condition     = aws_vpc_security_group_egress_rule.cache[0].referenced_security_group_id == "sg-0cache00000000000" && aws_vpc_security_group_egress_rule.cache[0].from_port == 6379 && aws_vpc_security_group_egress_rule.cache[0].to_port == 6379
    error_message = "Las tareas deben poder llegar a la caché solo por el puerto de Valkey."
  }

  assert {
    condition     = can(regex("^[a-zA-Z0-9. _:/()#,@+=&;{}!$*-]*$", aws_vpc_security_group_egress_rule.cache[0].description))
    error_message = "EC2 rechaza la descripción de una regla con tildes u otros caracteres fuera de los que acepta."
  }
}

run "el_grupo_de_logs_de_la_api_se_publica" {
  command = apply

  assert {
    condition     = output.grupo_logs_name == "/puriy-project/dev/api"
    error_message = "La API debe publicar el nombre de su grupo de logs para que observacion vigile sus errores."
  }
}
run "pasar_de_spot_a_fargate_no_frena_el_despliegue" {
  command = plan

  assert {
    condition     = aws_ecs_service.this.force_new_deployment == true
    error_message = "Cambiar entre Spot y Fargate normal en un servicio que ya existe exige un despliegue nuevo, y sin él el plan falla."
  }
}

run "pasar_el_trabajador_de_spot_a_fargate_no_frena_el_despliegue" {
  command = plan

  assert {
    condition     = aws_ecs_service.trabajador.force_new_deployment == true
    error_message = "El trabajador cambia de Spot igual que la API, y sin un despliegue nuevo el plan falla."
  }
}
