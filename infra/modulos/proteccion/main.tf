locals {
  nombre = "${var.proyecto}-${var.entorno}"
  # CloudFront solo acepta un WAF creado en us-east-1, aunque el resto de Puriy viva en São Paulo.
  region       = "us-east-1"
  nombre_logs  = "aws-waf-logs-${local.nombre}"
  metricas_waf = replace(local.nombre, "-", "")
}

data "aws_caller_identity" "this" {}

resource "aws_wafv2_web_acl" "this" {
  region = local.region

  name        = "${local.nombre}-web"
  description = "Protege la web y la API de ${local.nombre} en CloudFront."
  scope       = "CLOUDFRONT"

  default_action {
    allow {}
  }

  rule {
    name     = "entradas-maliciosas"
    priority = 10

    override_action {
      none {}
    }

    statement {
      managed_rule_group_statement {
        name        = "AWSManagedRulesKnownBadInputsRuleSet"
        vendor_name = "AWS"
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${local.metricas_waf}EntradasMaliciosas"
      sampled_requests_enabled   = true
    }
  }

  # Frena los registros automáticos: crear la cuenta, pedir otro código y confirmarlo. WAF mira hasta
  # 10 minutos atrás; la API cuenta además la hora completa.
  rule {
    name     = "limite-registros"
    priority = 15

    action {
      block {
        custom_response {
          response_code = 429
        }
      }
    }

    statement {
      rate_based_statement {
        limit                 = var.limite_registros_por_ip
        evaluation_window_sec = 600
        aggregate_key_type    = "IP"

        scope_down_statement {
          and_statement {
            statement {
              byte_match_statement {
                search_string         = "/api/cuentas"
                positional_constraint = "STARTS_WITH"

                field_to_match {
                  uri_path {}
                }

                text_transformation {
                  priority = 0
                  type     = "LOWERCASE"
                }
              }
            }

            statement {
              byte_match_statement {
                search_string         = "POST"
                positional_constraint = "EXACTLY"

                field_to_match {
                  method {}
                }

                text_transformation {
                  priority = 0
                  type     = "NONE"
                }
              }
            }
          }
        }
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${local.metricas_waf}LimiteRegistros"
      sampled_requests_enabled   = true
    }
  }

  rule {
    name     = "limite-api"
    priority = 20

    action {
      block {}
    }

    statement {
      rate_based_statement {
        limit                 = var.limite_api_por_ip
        evaluation_window_sec = 300
        aggregate_key_type    = "IP"

        scope_down_statement {
          byte_match_statement {
            search_string         = "/api/"
            positional_constraint = "STARTS_WITH"

            field_to_match {
              uri_path {}
            }

            text_transformation {
              priority = 0
              type     = "LOWERCASE"
            }
          }
        }
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${local.metricas_waf}LimiteApi"
      sampled_requests_enabled   = true
    }
  }

  # Sin cuenta no hay nadie a quien frenar por su nombre, así que se frena la conexión: pasado el
  # límite, el navegador resuelve un desafío y una persona real sigue comprando sin notarlo.
  rule {
    name     = "desafio-compras-sin-cuenta"
    priority = 30

    action {
      challenge {}
    }

    statement {
      rate_based_statement {
        limit                 = var.limite_compras_sin_cuenta_por_ip
        evaluation_window_sec = 300
        aggregate_key_type    = "IP"

        scope_down_statement {
          and_statement {
            statement {
              not_statement {
                statement {
                  size_constraint_statement {
                    comparison_operator = "GT"
                    size                = 0

                    field_to_match {
                      single_header {
                        name = "authorization"
                      }
                    }

                    text_transformation {
                      priority = 0
                      type     = "NONE"
                    }
                  }
                }
              }
            }

            statement {
              or_statement {
                statement {
                  byte_match_statement {
                    search_string         = "/apartados"
                    positional_constraint = "ENDS_WITH"

                    field_to_match {
                      uri_path {}
                    }

                    text_transformation {
                      priority = 0
                      type     = "LOWERCASE"
                    }
                  }
                }

                statement {
                  byte_match_statement {
                    search_string         = "/api/compras/"
                    positional_constraint = "STARTS_WITH"

                    field_to_match {
                      uri_path {}
                    }

                    text_transformation {
                      priority = 0
                      type     = "LOWERCASE"
                    }
                  }
                }
              }
            }
          }
        }
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${local.metricas_waf}DesafioComprasSinCuenta"
      sampled_requests_enabled   = true
    }
  }

  visibility_config {
    cloudwatch_metrics_enabled = true
    metric_name                = "${local.metricas_waf}Web"
    sampled_requests_enabled   = true
  }

  tags = {
    Name = "${local.nombre}-web"
  }
}

# Protege las APIs que viven en la región del entorno, como la que recibe los avisos de la pasarela.
# Sus pedidos ya quedan en los logs de acceso de cada API, por eso no lleva registros propios.
resource "aws_wafv2_web_acl" "regional" {
  #checkov:skip=CKV2_AWS_31:cada pedido ya queda en los logs de acceso del stage de API Gateway que protege
  name        = "${local.nombre}-regional"
  description = "Protege las APIs de ${local.nombre} en la region del entorno."
  scope       = "REGIONAL"

  default_action {
    allow {}
  }

  rule {
    name     = "entradas-maliciosas"
    priority = 10

    override_action {
      none {}
    }

    statement {
      managed_rule_group_statement {
        name        = "AWSManagedRulesKnownBadInputsRuleSet"
        vendor_name = "AWS"
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${local.metricas_waf}RegionalEntradasMaliciosas"
      sampled_requests_enabled   = true
    }
  }

  rule {
    name     = "limite-por-ip"
    priority = 20

    action {
      block {}
    }

    statement {
      rate_based_statement {
        limit                 = var.limite_regional_por_ip
        evaluation_window_sec = 300
        aggregate_key_type    = "IP"
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "${local.metricas_waf}RegionalLimite"
      sampled_requests_enabled   = true
    }
  }

  visibility_config {
    cloudwatch_metrics_enabled = true
    metric_name                = "${local.metricas_waf}Regional"
    sampled_requests_enabled   = true
  }

  tags = {
    Name = "${local.nombre}-regional"
  }
}
