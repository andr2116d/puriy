mock_provider "aws" {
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

  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:us-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_cloudwatch_log_group" {
    defaults = {
      arn = "arn:aws:logs:us-east-1:123456789012:log-group:aws-waf-logs-puriy-project-dev"
    }
  }

  mock_resource "aws_wafv2_web_acl" {
    defaults = {
      arn                         = "arn:aws:wafv2:us-east-1:123456789012:global/webacl/puriy-project-dev-web/00000000-0000-0000-0000-000000000000"
      application_integration_url = "https://abc123.edge.sdk.awswaf.com/abc123/def456/"
    }
  }
}

variables {
  proyecto            = "puriy-project"
  entorno             = "dev"
  retencion_logs_dias = 30
}

run "el_waf_protege_cloudfront_desde_us_east_1" {
  command = plan

  assert {
    condition     = aws_wafv2_web_acl.this.scope == "CLOUDFRONT" && aws_wafv2_web_acl.this.region == "us-east-1"
    error_message = "El WAF de CloudFront debe crearse en us-east-1, porque AWS no lo acepta en otra región."
  }

  assert {
    condition     = one(aws_wafv2_web_acl.this.default_action[0].allow[*]) != null
    error_message = "Por defecto el WAF debe dejar pasar lo que ninguna regla bloquea."
  }

  assert {
    condition     = aws_wafv2_web_acl.this.name == "puriy-project-dev-web"
    error_message = "El nombre en AWS debe llevar el proyecto y el entorno."
  }
}

run "la_descripcion_cumple_lo_que_acepta_waf" {
  command = plan

  assert {
    condition = alltrue([
      for descripcion in [aws_wafv2_web_acl.this.description, aws_wafv2_web_acl.regional.description] :
      can(regex("^[\\w+=:#@/\\-,.][\\w+=:#@/\\-,.\\s]+[\\w+=:#@/\\-,.]$", descripcion))
    ])
    error_message = "WAF solo acepta letras sin tilde, números, espacios y algunos signos en la descripción; con una tilde rechaza crear el WAF."
  }
}

run "limita_los_pedidos_a_la_api_por_ip" {
  command = plan

  assert {
    condition = anytrue([
      for regla in aws_wafv2_web_acl.this.rule :
      regla.name == "limite-api" &&
      one(regla.action[0].block[*]) != null &&
      regla.statement[0].rate_based_statement[0].limit == 2000 &&
      regla.statement[0].rate_based_statement[0].evaluation_window_sec == 300 &&
      regla.statement[0].rate_based_statement[0].aggregate_key_type == "IP"
    ])
    error_message = "Una misma IP debe quedar bloqueada al pasar de 2 000 pedidos en 5 minutos."
  }

  assert {
    condition = anytrue([
      for regla in aws_wafv2_web_acl.this.rule :
      regla.name == "limite-api" &&
      regla.statement[0].rate_based_statement[0].scope_down_statement[0].byte_match_statement[0].search_string == "/api/" &&
      regla.statement[0].rate_based_statement[0].scope_down_statement[0].byte_match_statement[0].positional_constraint == "STARTS_WITH" &&
      one(regla.statement[0].rate_based_statement[0].scope_down_statement[0].byte_match_statement[0].field_to_match[0].uri_path[*]) != null
    ])
    error_message = "El límite debe contar solo los pedidos a /api, no los archivos de la web."
  }
}

run "el_limite_cambia_por_entorno" {
  command = plan

  variables {
    limite_api_por_ip = 500
  }

  assert {
    condition = anytrue([
      for regla in aws_wafv2_web_acl.this.rule :
      regla.name == "limite-api" && regla.statement[0].rate_based_statement[0].limit == 500
    ])
    error_message = "El límite debe salir de la variable."
  }
}

run "bloquea_entradas_maliciosas_conocidas" {
  command = plan

  assert {
    condition = anytrue([
      for regla in aws_wafv2_web_acl.this.rule :
      regla.name == "entradas-maliciosas" &&
      regla.statement[0].managed_rule_group_statement[0].name == "AWSManagedRulesKnownBadInputsRuleSet" &&
      regla.statement[0].managed_rule_group_statement[0].vendor_name == "AWS" &&
      one(regla.override_action[0].none[*]) != null
    ])
    error_message = "El WAF debe aplicar la regla de AWS contra entradas maliciosas conocidas, como Log4j."
  }
}

run "registra_los_pedidos_cifrados" {
  command = apply

  assert {
    condition     = startswith(aws_cloudwatch_log_group.this.name, "aws-waf-logs-") && aws_cloudwatch_log_group.this.region == "us-east-1"
    error_message = "WAF solo escribe en grupos de logs que empiezan con aws-waf-logs-, en su misma región."
  }

  assert {
    condition     = aws_cloudwatch_log_group.this.kms_key_id == aws_kms_key.this.arn && aws_kms_key.this.enable_key_rotation
    error_message = "Los registros deben cifrarse con una llave propia que rota."
  }

  assert {
    condition     = aws_cloudwatch_log_group.this.retention_in_days == 30
    error_message = "Los registros deben guardarse los días que recibe el módulo."
  }

  assert {
    condition     = aws_wafv2_web_acl_logging_configuration.this.resource_arn == aws_wafv2_web_acl.this.arn && contains(aws_wafv2_web_acl_logging_configuration.this.log_destination_configs, aws_cloudwatch_log_group.this.arn)
    error_message = "El WAF debe enviar sus registros a su grupo de logs."
  }

  assert {
    condition = anytrue([
      for campo in aws_wafv2_web_acl_logging_configuration.this.redacted_fields :
      one(campo.single_header[*].name) == "authorization"
    ])
    error_message = "Los registros no deben guardar el token de sesión."
  }
}

run "metricas_en_cada_regla" {
  command = plan

  assert {
    condition = alltrue([
      for regla in aws_wafv2_web_acl.this.rule :
      regla.visibility_config[0].cloudwatch_metrics_enabled && regla.visibility_config[0].sampled_requests_enabled
    ])
    error_message = "Cada regla debe publicar métricas y muestras para ver qué bloquea."
  }
}

run "desafia_a_quien_compra_sin_cuenta_muchas_veces" {
  command = plan

  assert {
    condition = anytrue([
      for regla in aws_wafv2_web_acl.this.rule :
      regla.name == "desafio-compras-sin-cuenta" &&
      one(regla.action[0].challenge[*]) != null &&
      regla.statement[0].rate_based_statement[0].limit == 100 &&
      regla.statement[0].rate_based_statement[0].evaluation_window_sec == 300 &&
      regla.statement[0].rate_based_statement[0].aggregate_key_type == "IP"
    ])
    error_message = "Una IP que pasa de 100 pedidos de compra sin cuenta en 5 minutos debe resolver un desafío antes de seguir."
  }

  assert {
    condition = anytrue([
      for regla in aws_wafv2_web_acl.this.rule :
      regla.name == "desafio-compras-sin-cuenta" &&
      one(regla.statement[0].rate_based_statement[0].scope_down_statement[0].and_statement[0].statement[0].not_statement[0].statement[0].size_constraint_statement[0].field_to_match[0].single_header[*].name) == "authorization"
    ])
    error_message = "El desafío solo debe contar los pedidos sin sesión, porque quien compra con cuenta ya se identificó."
  }

  assert {
    condition = anytrue([
      for regla in aws_wafv2_web_acl.this.rule :
      regla.name == "desafio-compras-sin-cuenta" &&
      toset([
        for condicion in regla.statement[0].rate_based_statement[0].scope_down_statement[0].and_statement[0].statement[1].or_statement[0].statement :
        "${condicion.byte_match_statement[0].positional_constraint} ${condicion.byte_match_statement[0].search_string}"
      ]) == toset(["ENDS_WITH /apartados", "STARTS_WITH /api/compras/"])
    ])
    error_message = "El desafío debe contar solo los pedidos que apartan asientos o avanzan una compra, no la búsqueda de viajes."
  }
}

run "el_limite_del_desafio_cambia_por_entorno" {
  command = plan

  variables {
    limite_compras_sin_cuenta_por_ip = 30
  }

  assert {
    condition = anytrue([
      for regla in aws_wafv2_web_acl.this.rule :
      regla.name == "desafio-compras-sin-cuenta" && regla.statement[0].rate_based_statement[0].limit == 30
    ])
    error_message = "El límite del desafío debe salir de la variable."
  }
}

run "rechaza_un_limite_de_desafio_menor_al_de_waf" {
  command = plan

  variables {
    limite_compras_sin_cuenta_por_ip = 5
  }

  expect_failures = [var.limite_compras_sin_cuenta_por_ip]
}

run "rechaza_un_limite_menor_al_de_waf" {
  command = plan

  variables {
    limite_api_por_ip = 5
  }

  expect_failures = [var.limite_api_por_ip]
}

run "la_web_recibe_la_direccion_del_sdk_del_desafio" {
  command = apply

  assert {
    condition     = output.desafio == { url = "https://abc123.edge.sdk.awswaf.com/abc123/def456/", origen = "https://abc123.edge.sdk.awswaf.com" }
    error_message = "La web debe recibir la dirección del SDK con que resuelve el desafío, y su CSP solo el origen, sin la ruta."
  }
}

run "sin_la_direccion_del_sdk_la_web_no_recibe_el_desafio" {
  command   = apply
  state_key = "waf-sin-regla-de-desafio"

  override_resource {
    target = aws_wafv2_web_acl.this
    values = {
      arn                         = "arn:aws:wafv2:us-east-1:123456789012:global/webacl/puriy-project-dev-web/00000000-0000-0000-0000-000000000000"
      application_integration_url = ""
    }
  }

  assert {
    condition     = output.desafio == null
    error_message = "AWS deja la dirección vacía hasta que el WAF tiene la regla de desafío; mientras tanto el plan no debe fallar y la web no recibe el SDK."
  }
}

run "el_waf_regional_protege_las_apis_de_sao_paulo" {
  command = apply

  assert {
    condition     = aws_wafv2_web_acl.regional.scope == "REGIONAL" && aws_wafv2_web_acl.regional.name == "puriy-project-dev-regional"
    error_message = "El WAF regional debe vivir en la región del entorno, la de las APIs que protege."
  }

  assert {
    condition = anytrue([
      for regla in aws_wafv2_web_acl.regional.rule :
      one(regla.statement).managed_rule_group_statement[0].name == "AWSManagedRulesKnownBadInputsRuleSet"
      if length(one(regla.statement).managed_rule_group_statement) > 0
    ])
    error_message = "El WAF regional debe bloquear las entradas maliciosas conocidas, como Log4j."
  }

  assert {
    condition = anytrue([
      for regla in aws_wafv2_web_acl.regional.rule :
      one(regla.statement).rate_based_statement[0].limit == 2000 && length(regla.action[0].block) == 1
      if length(one(regla.statement).rate_based_statement) > 0
    ])
    error_message = "El WAF regional debe bloquear a una IP que manda más pedidos de los esperados en 5 minutos."
  }

  assert {
    condition     = output.web_acl_regional_arn == aws_wafv2_web_acl.regional.arn
    error_message = "El módulo debe dar el ARN del WAF regional para asociarlo a cada API."
  }
}

run "frena_los_registros_automaticos_por_ip" {
  command = plan

  assert {
    condition = anytrue([
      for regla in aws_wafv2_web_acl.this.rule :
      regla.name == "limite-registros" &&
      regla.priority < 20 &&
      regla.action[0].block[0].custom_response[0].response_code == 429 &&
      regla.statement[0].rate_based_statement[0].limit == 10 &&
      regla.statement[0].rate_based_statement[0].evaluation_window_sec == 600 &&
      regla.statement[0].rate_based_statement[0].aggregate_key_type == "IP"
    ])
    error_message = "Más de 10 registros desde una IP en 10 minutos, la ventana más larga de WAF, deben responder 429 antes que el límite general."
  }

  assert {
    condition = anytrue([
      for regla in aws_wafv2_web_acl.this.rule :
      regla.name == "limite-registros" &&
      toset([
        for condicion in regla.statement[0].rate_based_statement[0].scope_down_statement[0].and_statement[0].statement :
        condicion.byte_match_statement[0].search_string
      ]) == toset(["/api/cuentas", "POST"])
    ])
    error_message = "El límite de registros solo debe contar los POST a /api/cuentas."
  }
}
