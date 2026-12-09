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
    grupos_permitidos_ids = ["sg-0123456789abcdef0"]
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
