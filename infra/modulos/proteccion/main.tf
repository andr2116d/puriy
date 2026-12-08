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
  description = "Protege la web y la API de ${local.nombre} detrás de CloudFront."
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

  visibility_config {
    cloudwatch_metrics_enabled = true
    metric_name                = "${local.metricas_waf}Web"
    sampled_requests_enabled   = true
  }

  tags = {
    Name = "${local.nombre}-web"
  }
}
