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

  mock_resource "aws_sqs_queue" {
    defaults = {
      arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-avisos-pago.fifo"
    }
  }

  mock_resource "aws_iam_role" {
    defaults = {
      arn = "arn:aws:iam::123456789012:role/puriy-project-dev-avisos-pago"
    }
  }

  mock_resource "aws_cloudwatch_log_group" {
    defaults = {
      arn = "arn:aws:logs:sa-east-1:123456789012:log-group:/puriy-project/dev/avisos-pago/api"
    }
  }

  mock_resource "aws_api_gateway_rest_api" {
    defaults = {
      id               = "abc123defg"
      root_resource_id = "raiz123456"
      execution_arn    = "arn:aws:execute-api:sa-east-1:123456789012:abc123defg"
    }
  }

  mock_resource "aws_api_gateway_stage" {
    defaults = {
      arn        = "arn:aws:apigateway:sa-east-1::/restapis/abc123defg/stages/v1"
      invoke_url = "https://abc123defg.execute-api.sa-east-1.amazonaws.com/v1"
    }
  }

  mock_resource "aws_scheduler_schedule_group" {
    defaults = {
      arn = "arn:aws:scheduler:sa-east-1:123456789012:schedule-group/puriy-project-dev-pagos"
    }
  }
}

variables {
  proyecto              = "puriy-project"
  entorno               = "dev"
  funcion_conciliar_arn = "arn:aws:lambda:sa-east-1:123456789012:function:puriy-project-dev-conciliar-pagos"
  waf = {
    web_acl_arn = "arn:aws:wafv2:sa-east-1:123456789012:regional/webacl/puriy-project-dev-regional/00000000-0000-0000-0000-000000000000"
  }
  red = {
    vpc_id = "vpc-0123456789abcdef0"
  }
  proxy_grupo_seguridad_id = "sg-0proxy0000000000"
  retencion_logs_dias      = 30
}

run "los_avisos_esperan_en_una_cola_fifo_por_compra_con_su_cola_de_errores" {
  command = apply

  assert {
    condition     = aws_sqs_queue.avisos.name == "puriy-project-dev-avisos-pago.fifo" && aws_sqs_queue.avisos.fifo_queue && aws_sqs_queue.avisos.sqs_managed_sse_enabled
    error_message = "Los avisos deben esperar en una cola FIFO cifrada, así los de una misma compra se atienden en orden."
  }

  assert {
    condition     = jsondecode(aws_sqs_queue.avisos.redrive_policy).maxReceiveCount == 5 && jsondecode(aws_sqs_queue.avisos.redrive_policy).deadLetterTargetArn == aws_sqs_queue.errores.arn
    error_message = "Tras cinco intentos fallidos, el aviso debe pasar a la cola de errores."
  }

  assert {
    condition     = aws_sqs_queue.errores.fifo_queue && aws_sqs_queue.errores.message_retention_seconds == 1209600
    error_message = "La cola de errores debe ser FIFO, como la de avisos, y guardar cada aviso 14 días para revisarlo."
  }

  assert {
    condition     = aws_sqs_queue.avisos.visibility_timeout_seconds >= 6 * 30
    error_message = "Un aviso debe quedar oculto al menos seis veces lo que puede tardar la Lambda que lo atiende, como pide AWS."
  }
}

run "la_api_deja_en_la_cola_solo_los_identificadores_del_aviso" {
  command = apply

  assert {
    condition     = aws_api_gateway_rest_api.this.endpoint_configuration[0].types == tolist(["REGIONAL"])
    error_message = "La API debe ser regional, para el WAF de la región."
  }

  assert {
    condition     = aws_api_gateway_method.aviso.http_method == "POST" && aws_api_gateway_resource.avisos.path_part == "avisos"
    error_message = "La pasarela debe mandar sus avisos con POST a /avisos."
  }

  assert {
    condition     = aws_api_gateway_integration.aviso.type == "AWS" && aws_api_gateway_integration.aviso.uri == "arn:aws:apigateway:sa-east-1:sqs:path/123456789012/puriy-project-dev-avisos-pago.fifo"
    error_message = "La API debe dejar el aviso directo en la cola, sin una Lambda en medio, para responder en menos de un segundo."
  }

  assert {
    condition = alltrue([
      strcontains(aws_api_gateway_integration.aviso.request_templates["application/json"], "MessageGroupId"),
      strcontains(aws_api_gateway_integration.aviso.request_templates["application/json"], "compra_id"),
      strcontains(aws_api_gateway_integration.aviso.request_templates["application/json"], "MessageDeduplicationId"),
      !strcontains(aws_api_gateway_integration.aviso.request_templates["application/json"], "$input.body"),
    ])
    error_message = "La cola debe recibir el aviso agrupado por compra y sin repetir el mismo aviso, y nunca el cuerpo completo, que puede traer datos de la persona."
  }

  assert {
    condition     = aws_api_gateway_integration.aviso.passthrough_behavior == "NEVER"
    error_message = "Un aviso con otro tipo de contenido no debe pasar tal cual a la cola."
  }
}

run "solo_api_gateway_de_esta_api_deja_avisos_y_solo_en_su_cola" {
  command = apply

  assert {
    condition = alltrue([
      for s in data.aws_iam_policy_document.confianza_api.statement :
      alltrue([for p in s.principals : p.identifiers == toset(["apigateway.amazonaws.com"])])
      && anytrue([for c in s.condition : c.variable == "aws:SourceArn" && c.values == tolist(["arn:aws:execute-api:sa-east-1:123456789012:abc123defg/*"])])
    ])
    error_message = "Solo esta API debe poder asumir el rol que deja los avisos en la cola."
  }

  assert {
    condition = alltrue([
      for s in data.aws_iam_policy_document.dejar_avisos.statement :
      s.actions == toset(["sqs:SendMessage"]) && s.resources == toset([aws_sqs_queue.avisos.arn])
    ])
    error_message = "El rol de la API solo debe poder dejar mensajes en la cola de avisos."
  }
}

run "el_stage_registra_cada_pedido_limita_la_carga_y_lleva_el_waf" {
  command = apply

  assert {
    condition     = aws_api_gateway_stage.this.xray_tracing_enabled && aws_api_gateway_stage.this.access_log_settings[0].destination_arn == aws_cloudwatch_log_group.api.arn
    error_message = "Cada pedido debe quedar en los logs de acceso y en las trazas."
  }

  assert {
    condition     = !strcontains(aws_api_gateway_stage.this.access_log_settings[0].format, "$input")
    error_message = "Los logs de acceso no deben guardar el cuerpo del aviso."
  }

  assert {
    condition     = aws_api_gateway_method_settings.this.settings[0].throttling_rate_limit == 50 && aws_api_gateway_method_settings.this.settings[0].throttling_burst_limit == 100
    error_message = "La API debe limitar los avisos por segundo, para que una ráfaga no llene la cola."
  }

  assert {
    condition     = aws_wafv2_web_acl_association.this[0].resource_arn == aws_api_gateway_stage.this.arn && aws_wafv2_web_acl_association.this[0].web_acl_arn == var.waf.web_acl_arn
    error_message = "El WAF regional debe proteger el stage de la API."
  }

  assert {
    condition     = output.url_avisos == "https://abc123defg.execute-api.sa-east-1.amazonaws.com/v1/avisos"
    error_message = "El módulo debe dar la dirección donde la pasarela manda sus avisos."
  }
}

run "cada_5_minutos_se_concilian_los_pagos_en_revision" {
  command = apply

  assert {
    condition     = aws_scheduler_schedule.conciliar.schedule_expression == "rate(5 minutes)" && aws_scheduler_schedule.conciliar.target[0].arn == var.funcion_conciliar_arn
    error_message = "La conciliación debe correr cada 5 minutos."
  }

  assert {
    condition = alltrue([
      for s in data.aws_iam_policy_document.confianza_horario.statement :
      anytrue([for c in s.condition : c.variable == "aws:SourceArn" && c.values == tolist([aws_scheduler_schedule_group.this.arn])])
    ])
    error_message = "Solo los horarios del grupo de pagos deben poder asumir el rol del horario."
  }

  assert {
    condition = alltrue([
      for s in data.aws_iam_policy_document.invocar_conciliacion.statement :
      s.actions == toset(["lambda:InvokeFunction"]) && s.resources == toset([var.funcion_conciliar_arn])
    ])
    error_message = "El horario solo debe poder invocar la Lambda que concilia."
  }
}

run "las_lambdas_solo_salen_por_https_y_al_proxy" {
  command = apply

  assert {
    condition     = aws_vpc_security_group_egress_rule.proxy[0].referenced_security_group_id == var.proxy_grupo_seguridad_id && aws_vpc_security_group_egress_rule.proxy[0].to_port == 5432
    error_message = "Las Lambdas deben llegar a PostgreSQL solo en el proxy."
  }

  assert {
    condition     = aws_vpc_security_group_egress_rule.https[0].to_port == 443 && output.grupo_seguridad_id == aws_security_group.this[0].id
    error_message = "Las Lambdas deben salir por HTTPS a AWS y a la pasarela, y el módulo debe dar su grupo."
  }

  assert {
    condition = alltrue([
      for descripcion in [aws_security_group.this[0].description, aws_vpc_security_group_egress_rule.https[0].description, aws_vpc_security_group_egress_rule.proxy[0].description] :
      can(regex("^[a-zA-Z0-9. _:/()#,@+=&;{}!$*-]*$", descripcion))
    ])
    error_message = "EC2 rechaza la descripción de un grupo o una regla con tildes u otros caracteres fuera de los que acepta."
  }
}

run "en_local_no_hay_waf_ni_red" {
  command = apply

  variables {
    entorno                  = "local"
    waf                      = null
    red                      = null
    proxy_grupo_seguridad_id = null
  }

  assert {
    condition     = length(aws_wafv2_web_acl_association.this) == 0 && length(aws_security_group.this) == 0 && output.grupo_seguridad_id == null
    error_message = "En local no hay WAF ni VPC."
  }
}

run "rechaza_un_entorno_desconocido" {
  command = plan

  variables {
    entorno = "staging"
  }

  expect_failures = [var.entorno]
}
