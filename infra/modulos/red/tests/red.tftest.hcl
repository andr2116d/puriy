# Con el provider simulado, apply no crea nada en AWS: solo inventa los ID para poder compararlos.
mock_provider "aws" {
  # El simulador inventa texto al azar como JSON de las políticas; el provider exige un JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  # El provider revisa que estos atributos sean ARN de verdad.
  mock_resource "aws_cloudwatch_log_group" {
    defaults = {
      arn = "arn:aws:logs:sa-east-1:123456789012:log-group:/puriy-project/dev/red/flujo"
    }
  }

  mock_resource "aws_iam_role" {
    defaults = {
      arn = "arn:aws:iam::123456789012:role/puriy-project-dev-red-flujo"
    }
  }

  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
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
}

variables {
  nat_habilitado    = true
  proyecto          = "puriy-project"
  entorno           = "dev"
  cidr              = "10.10.0.0/16"
  zonas             = ["sa-east-1a", "sa-east-1b"]
  dominios_externos = ["api.culqi.com"]
}

run "las_subredes_quedan_en_dos_zonas_sin_ip_publica" {
  command = apply

  assert {
    condition     = length(aws_subnet.publica) == 2 && length(aws_subnet.privada) == 2 && length(aws_subnet.datos) == 2
    error_message = "Cada capa de la red debe tener una subred por zona."
  }

  assert {
    condition     = toset([for s in aws_subnet.privada : s.availability_zone]) == toset(["sa-east-1a", "sa-east-1b"])
    error_message = "Las subredes privadas deben repartirse entre las dos zonas."
  }

  assert {
    condition     = alltrue([for s in concat(values(aws_subnet.publica), values(aws_subnet.privada), values(aws_subnet.datos)) : !s.map_public_ip_on_launch])
    error_message = "Ninguna subred debe dar IP pública a lo que se crea en ella."
  }

  assert {
    condition     = aws_vpc.this.enable_dns_support && aws_vpc.this.enable_dns_hostnames
    error_message = "La VPC necesita DNS para que los endpoints privados respondan con IP internas."
  }
}

run "la_capa_de_datos_no_tiene_salida_a_internet" {
  command = apply

  assert {
    condition = alltrue([
      for ruta in concat([aws_route.publica_salida], values(aws_route.privada_salida)) : ruta.route_table_id != aws_route_table.datos.id
    ])
    error_message = "La tabla de rutas de datos no debe tener ninguna ruta hacia afuera de la VPC."
  }

  assert {
    condition = alltrue([
      for regla in concat(values(aws_network_acl_rule.datos_entrada), [aws_network_acl_rule.datos_salida]) : regla.cidr_block == "10.10.0.0/16"
    ])
    error_message = "La capa de datos solo debe aceptar y enviar tráfico dentro de la VPC."
  }

  assert {
    condition     = toset([for regla in aws_network_acl_rule.datos_entrada : regla.from_port]) == toset([5432, 6379])
    error_message = "La capa de datos solo debe aceptar los puertos de PostgreSQL y Valkey."
  }

  assert {
    condition     = toset(aws_network_acl.datos.subnet_ids) == toset([for s in aws_subnet.datos : s.id])
    error_message = "La lista de control de datos debe cubrir todas las subredes de datos."
  }
}

run "un_solo_nat_si_no_es_por_zona" {
  command = apply

  assert {
    condition     = length(aws_nat_gateway.this) == 1
    error_message = "Sin NAT por zona debe haber un solo NAT."
  }

  assert {
    condition     = alltrue([for ruta in aws_route.privada_salida : ruta.nat_gateway_id == aws_nat_gateway.this["sa-east-1a"].id])
    error_message = "Todas las subredes privadas deben salir por el único NAT."
  }
}

run "sin_nat_las_subredes_privadas_no_salen_a_internet" {
  command = apply

  variables {
    nat_habilitado = false
  }

  assert {
    condition     = length(aws_nat_gateway.this) == 0 && length(aws_eip.nat) == 0
    error_message = "Sin NAT no debe haber NAT ni IP pública que pagar."
  }

  assert {
    condition     = length(aws_route.privada_salida) == 0
    error_message = "Sin NAT las subredes privadas no deben tener ruta hacia afuera."
  }

  assert {
    condition     = output.nat_public_ips == []
    error_message = "Sin NAT no hay IP de salida que registrar."
  }
}

run "un_nat_por_zona_si_se_pide" {
  command = apply

  variables {
    nat_por_zona = true
  }

  assert {
    condition     = length(aws_nat_gateway.this) == 2
    error_message = "Con NAT por zona debe haber uno en cada zona."
  }

  assert {
    condition     = alltrue([for zona, ruta in aws_route.privada_salida : ruta.nat_gateway_id == aws_nat_gateway.this[zona].id])
    error_message = "Cada subred privada debe salir por el NAT de su propia zona."
  }
}

run "el_grupo_por_defecto_no_deja_pasar_nada" {
  command = apply

  assert {
    condition     = length(aws_default_security_group.this.ingress) == 0 && length(aws_default_security_group.this.egress) == 0
    error_message = "El grupo de seguridad por defecto no debe tener reglas."
  }
}

run "el_trafico_queda_registrado_y_cifrado" {
  command = apply

  assert {
    condition     = aws_flow_log.this.traffic_type == "ALL"
    error_message = "Se debe registrar todo el tráfico, aceptado y rechazado."
  }

  assert {
    condition     = aws_cloudwatch_log_group.flujo.kms_key_id == aws_kms_key.this.arn
    error_message = "Los registros del tráfico deben cifrarse con la llave propia de la red."
  }

  assert {
    condition     = aws_cloudwatch_log_group.flujo.retention_in_days == 365
    error_message = "Los registros del tráfico deben guardarse un año."
  }

  assert {
    condition     = aws_kms_key.this.enable_key_rotation
    error_message = "La llave de la red debe rotar sola."
  }
}

run "solo_se_resuelven_aws_y_los_dominios_permitidos" {
  command = apply

  assert {
    condition     = contains(aws_route53_resolver_firewall_domain_list.permitidos.domains, "api.culqi.com.") && contains(aws_route53_resolver_firewall_domain_list.permitidos.domains, "*.amazonaws.com.")
    error_message = "La lista permitida debe tener los servicios de AWS y los dominios externos que se pasan."
  }

  assert {
    condition     = alltrue([for dominio in aws_route53_resolver_firewall_domain_list.permitidos.domains : endswith(dominio, ".")])
    error_message = "Los dominios deben terminar en punto, como los guarda AWS; si no, cada despliegue los vuelve a cambiar."
  }

  assert {
    condition     = aws_route53_resolver_firewall_domain_list.todos.domains == toset(["*."])
    error_message = "La segunda lista debe cubrir todos los dominios."
  }

  assert {
    condition     = aws_route53_resolver_firewall_rule.permitir.action == "ALLOW" && aws_route53_resolver_firewall_rule.bloquear.action == "BLOCK"
    error_message = "Primero se permite la lista y después se bloquea todo lo demás."
  }

  assert {
    condition     = aws_route53_resolver_firewall_rule.permitir.priority < aws_route53_resolver_firewall_rule.bloquear.priority
    error_message = "La regla que permite debe evaluarse antes que la que bloquea."
  }

  assert {
    condition     = aws_route53_resolver_firewall_config.this.firewall_fail_open == "DISABLED"
    error_message = "Si el filtro de DNS falla, la red debe bloquear en lugar de dejar pasar."
  }
}

run "s3_se_alcanza_por_dentro_y_solo_con_buckets_propios" {
  command = apply

  assert {
    condition     = aws_vpc_endpoint.s3.vpc_endpoint_type == "Gateway"
    error_message = "S3 debe alcanzarse con un endpoint de tipo gateway, que no cobra."
  }

  assert {
    condition     = toset(aws_vpc_endpoint.s3.route_table_ids) == toset([for t in aws_route_table.privada : t.id])
    error_message = "El endpoint de S3 debe estar en las tablas de rutas privadas."
  }

  assert {
    condition     = one(data.aws_iam_policy_document.endpoint_s3.statement[0].condition).variable == "aws:ResourceAccount"
    error_message = "Por el endpoint de S3 solo se debe llegar a buckets de la propia cuenta."
  }
}

run "sin_servicios_privados_no_hay_endpoints_de_interfaz" {
  command = apply

  assert {
    condition     = length(aws_vpc_endpoint.interfaz) == 0 && length(aws_security_group.endpoints) == 0
    error_message = "Sin servicios privados no se debe pagar por endpoints de interfaz."
  }
}

run "los_servicios_privados_solo_aceptan_https_desde_las_subredes_privadas" {
  command = apply

  variables {
    servicios_privados = ["ecr.api", "logs"]
  }

  assert {
    condition     = toset(keys(aws_vpc_endpoint.interfaz)) == toset(["ecr.api", "logs"])
    error_message = "Debe haber un endpoint por cada servicio privado."
  }

  assert {
    condition     = aws_vpc_endpoint.interfaz["logs"].service_name == "com.amazonaws.sa-east-1.logs" && aws_vpc_endpoint.interfaz["logs"].private_dns_enabled
    error_message = "Cada endpoint debe responder con el nombre normal del servicio, así el código no cambia."
  }

  assert {
    condition     = toset(aws_vpc_endpoint.interfaz["logs"].subnet_ids) == toset([for s in aws_subnet.privada : s.id])
    error_message = "Los endpoints deben estar en las subredes privadas de las dos zonas."
  }

  assert {
    condition = alltrue([
      for regla in aws_vpc_security_group_ingress_rule.endpoints : regla.from_port == 443 && regla.to_port == 443 && regla.ip_protocol == "tcp"
    ])
    error_message = "Los endpoints solo deben aceptar HTTPS."
  }

  assert {
    condition     = toset([for regla in aws_vpc_security_group_ingress_rule.endpoints : regla.cidr_ipv4]) == toset([for s in aws_subnet.privada : s.cidr_block])
    error_message = "Los endpoints solo deben aceptar conexiones desde las subredes privadas."
  }
}

run "los_endpoints_pueden_ir_en_una_sola_zona_para_ahorrar" {
  command = apply

  variables {
    servicios_privados = ["logs"]
    endpoints_por_zona = false
  }

  assert {
    condition     = aws_vpc_endpoint.interfaz["logs"].subnet_ids == toset([aws_subnet.privada["sa-east-1a"].id])
    error_message = "Sin endpoints por zona, cada endpoint debe estar solo en la subred privada de la primera zona, porque cada zona se cobra aparte."
  }

  assert {
    condition     = toset([for regla in aws_vpc_security_group_ingress_rule.endpoints : regla.cidr_ipv4]) == toset([for s in aws_subnet.privada : s.cidr_block])
    error_message = "Aunque el endpoint esté en una zona, debe aceptar conexiones desde las subredes privadas de todas."
  }
}

run "rechaza_una_sola_zona" {
  command = plan

  variables {
    zonas = ["sa-east-1a"]
  }

  expect_failures = [var.zonas]
}

run "rechaza_un_rango_demasiado_chico" {
  command = plan

  variables {
    cidr = "10.10.0.0/24"
  }

  expect_failures = [var.cidr]
}
