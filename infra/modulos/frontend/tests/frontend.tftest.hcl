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

  mock_data "aws_cloudfront_cache_policy" {
    defaults = {
      id = "00000000-0000-0000-0000-00000000cache"
    }
  }

  mock_data "aws_cloudfront_origin_request_policy" {
    defaults = {
      id = "00000000-0000-0000-0000-0000000orige"
    }
  }

  mock_data "aws_security_group" {
    defaults = {
      id = "sg-0cloudfront000000"
    }
  }

  # El provider revisa que estos atributos sean ARN de verdad.
  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_s3_bucket" {
    defaults = {
      arn                         = "arn:aws:s3:::puriy-project-dev-web-123456789012"
      bucket_regional_domain_name = "puriy-project-dev-web-123456789012.s3.sa-east-1.amazonaws.com"
    }
  }

  mock_resource "aws_cloudfront_distribution" {
    defaults = {
      arn            = "arn:aws:cloudfront::123456789012:distribution/EDFDVBD6EXAMPLE"
      domain_name    = "d111111abcdef8.cloudfront.net"
      hosted_zone_id = "Z2FDTNDATAQYW2"
    }
  }

  mock_resource "aws_cloudfront_function" {
    defaults = {
      arn = "arn:aws:cloudfront::123456789012:function/puriy-project-dev-spa"
    }
  }

  mock_resource "aws_acm_certificate" {
    defaults = {
      arn = "arn:aws:acm:us-east-1:123456789012:certificate/00000000-0000-0000-0000-000000000000"
      domain_validation_options = [
        {
          domain_name           = "dev.puriy.andr2116d.online"
          resource_record_name  = "_abc.dev.puriy.andr2116d.online."
          resource_record_type  = "CNAME"
          resource_record_value = "_xyz.acm-validations.aws."
        },
      ]
    }
  }

  mock_resource "aws_acm_certificate_validation" {
    defaults = {
      certificate_arn = "arn:aws:acm:us-east-1:123456789012:certificate/00000000-0000-0000-0000-000000000000"
    }
  }
}

variables {
  proyecto        = "puriy-project"
  entorno         = "dev"
  dominio         = "dev.puriy.andr2116d.online"
  zona_id         = "Z0123456789ABCDEFGHIJ"
  web_acl_arn     = "arn:aws:wafv2:us-east-1:123456789012:global/webacl/puriy-project-dev-web/00000000-0000-0000-0000-000000000000"
  vpc_id          = "vpc-0123456789abcdef0"
  balanceador_arn = "arn:aws:elasticloadbalancing:sa-east-1:123456789012:loadbalancer/app/puriy-project-dev-api/0123456789abcdef"
  dominio_api     = "api.dev.puriy.andr2116d.online"
  configuracion = {
    cognito = {
      region            = "sa-east-1"
      cliente_pasajeros = "cliente-pasajeros"
      cliente_personal  = "cliente-personal"
    }
  }
  proteccion_borrado_habilitada = true
}

run "el_bucket_es_privado_cifrado_y_versionado" {
  command = apply

  assert {
    condition = alltrue([
      aws_s3_bucket_public_access_block.this.block_public_acls,
      aws_s3_bucket_public_access_block.this.block_public_policy,
      aws_s3_bucket_public_access_block.this.ignore_public_acls,
      aws_s3_bucket_public_access_block.this.restrict_public_buckets,
    ])
    error_message = "El bucket de la web debe bloquear todo acceso público: solo CloudFront lo lee."
  }

  assert {
    condition     = one(aws_s3_bucket_ownership_controls.this.rule).object_ownership == "BucketOwnerEnforced" && aws_s3_bucket_versioning.this.versioning_configuration[0].status == "Enabled"
    error_message = "El bucket debe ser dueño de sus objetos, sin ACL, y guardar versiones para poder volver a una web anterior."
  }

  assert {
    condition     = one(one(aws_s3_bucket_server_side_encryption_configuration.this.rule).apply_server_side_encryption_by_default).sse_algorithm == "aws:kms" && one(one(aws_s3_bucket_server_side_encryption_configuration.this.rule).apply_server_side_encryption_by_default).kms_master_key_id == aws_kms_key.this.arn
    error_message = "Los archivos de la web deben cifrarse con la llave propia del módulo."
  }

  assert {
    condition     = anytrue([for regla in aws_s3_bucket_lifecycle_configuration.this.rule : length(regla.noncurrent_version_expiration) > 0 && regla.status == "Enabled"])
    error_message = "Las versiones viejas deben borrarse solas para no pagar por cada despliegue."
  }
}

run "solo_cloudfront_lee_el_bucket_y_solo_por_tls" {
  command = apply

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.bucket.statement :
      declaracion.actions == toset(["s3:GetObject"])
      && anytrue([for principal in declaracion.principals : principal.identifiers == toset(["cloudfront.amazonaws.com"])])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "AWS:SourceArn" && condicion.values == tolist([aws_cloudfront_distribution.this.arn])])
    ])
    error_message = "Solo la distribución de este entorno debe poder leer el bucket."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.bucket.statement :
      declaracion.effect == "Deny" && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:SecureTransport" && condicion.values == tolist(["false"])])
    ])
    error_message = "El bucket debe rechazar cualquier pedido sin TLS."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.llave.statement :
      anytrue([for principal in declaracion.principals : principal.identifiers == toset(["cloudfront.amazonaws.com"])])
      && declaracion.actions == toset(["kms:Decrypt"])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "AWS:SourceArn" && condicion.values == tolist([aws_cloudfront_distribution.this.arn])])
    ])
    error_message = "Solo la distribución de este entorno debe poder descifrar los archivos de la web."
  }
}

run "la_web_sale_por_https_con_su_dominio_y_el_waf" {
  command = apply

  assert {
    condition     = aws_cloudfront_distribution.this.aliases == toset(["dev.puriy.andr2116d.online"]) && aws_cloudfront_distribution.this.web_acl_id == var.web_acl_arn
    error_message = "La distribución debe responder en el dominio del entorno y pasar todo por el WAF."
  }

  assert {
    condition = (
      one(aws_cloudfront_distribution.this.viewer_certificate).acm_certificate_arn == aws_acm_certificate_validation.this.certificate_arn
      && one(aws_cloudfront_distribution.this.viewer_certificate).minimum_protocol_version == "TLSv1.2_2021"
      && one(aws_cloudfront_distribution.this.viewer_certificate).ssl_support_method == "sni-only"
    )
    error_message = "La web debe usar su certificado validado, con TLS 1.2 o más nuevo."
  }

  assert {
    condition     = aws_acm_certificate.this.region == "us-east-1" && aws_acm_certificate.this.domain_name == "dev.puriy.andr2116d.online" && aws_acm_certificate.this.validation_method == "DNS"
    error_message = "El certificado debe estar en us-east-1, la única región que acepta CloudFront, y validarse por DNS."
  }

  assert {
    condition     = one(aws_cloudfront_distribution.this.default_cache_behavior).viewer_protocol_policy == "redirect-to-https" && aws_cloudfront_distribution.this.price_class == "PriceClass_All"
    error_message = "La web debe ir siempre por HTTPS y servirse desde las ubicaciones de Sudamérica, que solo están en PriceClass_All."
  }
}

run "la_api_va_por_el_origen_privado" {
  command = apply

  assert {
    condition     = aws_cloudfront_vpc_origin.this.vpc_origin_endpoint_config[0].arn == var.balanceador_arn && aws_cloudfront_vpc_origin.this.vpc_origin_endpoint_config[0].origin_protocol_policy == "https-only"
    error_message = "CloudFront debe llegar al balanceador interno por la red de AWS y por HTTPS."
  }

  assert {
    condition = anytrue([
      for comportamiento in aws_cloudfront_distribution.this.ordered_cache_behavior :
      comportamiento.path_pattern == "/api/*"
      && comportamiento.target_origin_id == "api"
      && comportamiento.cache_policy_id == data.aws_cloudfront_cache_policy.sin_cache.id
      && contains(comportamiento.allowed_methods, "POST")
      && comportamiento.viewer_protocol_policy == "https-only"
    ])
    error_message = "Los pedidos a /api/* deben ir a la API sin caché, con todos los métodos y solo por HTTPS."
  }

  assert {
    condition = anytrue([
      for origen in aws_cloudfront_distribution.this.origin :
      origen.origin_id == "api" && origen.domain_name == "api.dev.puriy.andr2116d.online" && length(origen.vpc_origin_config) == 1
    ])
    error_message = "El origen de la API debe usar el VPC origin y el nombre del certificado del balanceador."
  }

  assert {
    condition     = data.aws_security_group.cloudfront.vpc_id == var.vpc_id && output.grupo_seguridad_cloudfront_id == data.aws_security_group.cloudfront.id
    error_message = "La salida debe dar el grupo que CloudFront crea en la VPC, para dejarlo entrar al balanceador."
  }
}

run "la_lista_de_ciudades_se_guarda_una_hora" {
  command = apply

  assert {
    condition = (
      aws_cloudfront_distribution.this.ordered_cache_behavior[0].path_pattern == "/api/ciudades"
      && aws_cloudfront_distribution.this.ordered_cache_behavior[0].target_origin_id == "api"
      && aws_cloudfront_distribution.this.ordered_cache_behavior[0].cache_policy_id == aws_cloudfront_cache_policy.ciudades.id
      && toset(aws_cloudfront_distribution.this.ordered_cache_behavior[0].allowed_methods) == toset(["GET", "HEAD"])
    )
    error_message = "/api/ciudades debe ir a la API con su propia caché y antes que /api/*, porque CloudFront toma el primer patrón que coincide."
  }

  assert {
    condition     = aws_cloudfront_cache_policy.ciudades.default_ttl == 3600 && aws_cloudfront_cache_policy.ciudades.max_ttl == 3600
    error_message = "La lista de ciudades debe guardarse una hora."
  }

  assert {
    condition = (
      one(aws_cloudfront_cache_policy.ciudades.parameters_in_cache_key_and_forwarded_to_origin[0].cookies_config).cookie_behavior == "none"
      && one(aws_cloudfront_cache_policy.ciudades.parameters_in_cache_key_and_forwarded_to_origin[0].headers_config).header_behavior == "none"
      && one(aws_cloudfront_cache_policy.ciudades.parameters_in_cache_key_and_forwarded_to_origin[0].query_strings_config).query_string_behavior == "none"
    )
    error_message = "La lista es la misma para todos, así que la llave de la caché no debe llevar cookies, cabeceras ni parámetros."
  }
}

run "las_rutas_de_la_web_devuelven_index" {
  command = apply

  assert {
    condition     = strcontains(aws_cloudfront_function.spa.code, "/index.html") && aws_cloudfront_function.spa.runtime == "cloudfront-js-2.0" && aws_cloudfront_function.spa.publish
    error_message = "Una ruta de la web que no es un archivo debe devolver index.html, para que el ruteador de Vue la resuelva."
  }

  assert {
    condition = anytrue([
      for asociacion in one(aws_cloudfront_distribution.this.default_cache_behavior).function_association :
      asociacion.event_type == "viewer-request" && asociacion.function_arn == aws_cloudfront_function.spa.arn
    ])
    error_message = "La función de la web solo debe ir en el comportamiento por defecto, nunca en /api/*."
  }
}

run "las_respuestas_llevan_cabeceras_de_seguridad" {
  command = apply

  assert {
    condition = (
      one(one(aws_cloudfront_response_headers_policy.this.security_headers_config).strict_transport_security).access_control_max_age_sec >= 31536000
      && one(one(aws_cloudfront_response_headers_policy.this.security_headers_config).frame_options).frame_option == "DENY"
      && one(one(aws_cloudfront_response_headers_policy.this.security_headers_config).content_type_options).override
    )
    error_message = "Las respuestas deben pedir HTTPS por un año, prohibir que la web se abra dentro de otra y no adivinar tipos de archivo."
  }

  assert {
    condition     = strcontains(one(one(aws_cloudfront_response_headers_policy.this.security_headers_config).content_security_policy).content_security_policy, "connect-src 'self' https://cognito-idp.sa-east-1.amazonaws.com")
    error_message = "La web solo debe poder conectarse a su propia API y a Cognito."
  }

  assert {
    condition     = one(aws_cloudfront_distribution.this.default_cache_behavior).response_headers_policy_id == aws_cloudfront_response_headers_policy.this.id && alltrue([for comportamiento in aws_cloudfront_distribution.this.ordered_cache_behavior : comportamiento.response_headers_policy_id == aws_cloudfront_response_headers_policy.this.id])
    error_message = "Todas las respuestas, también las de la API, deben llevar las cabeceras de seguridad."
  }
}

run "el_dominio_apunta_a_cloudfront" {
  command = apply

  assert {
    condition     = toset([for registro in aws_route53_record.web : registro.type]) == toset(["A", "AAAA"]) && alltrue([for registro in aws_route53_record.web : registro.name == "dev.puriy.andr2116d.online" && registro.zone_id == var.zona_id])
    error_message = "El dominio debe apuntar a CloudFront en IPv4 e IPv6."
  }

  assert {
    condition     = alltrue([for registro in aws_route53_record.web : one(registro.alias).name == aws_cloudfront_distribution.this.domain_name])
    error_message = "Los registros deben ser alias de la distribución."
  }
}

run "cada_entorno_sirve_su_configuracion_sin_cache" {
  command = apply

  assert {
    condition = jsondecode(aws_s3_object.configuracion.content) == {
      cognito = {
        region           = "sa-east-1"
        clientePasajeros = "cliente-pasajeros"
        clientePersonal  = "cliente-personal"
      }
    }
    error_message = "config.json debe llevar los clientes de Cognito del entorno con los nombres que lee la web."
  }

  assert {
    condition     = aws_s3_object.configuracion.key == "config.json" && aws_s3_object.configuracion.cache_control == "no-store" && aws_s3_object.configuracion.content_type == "application/json"
    error_message = "config.json no debe guardarse en caché, así un cambio de configuración se ve al instante."
  }

  assert {
    condition     = output.bucket_id == aws_s3_bucket.this.id && output.distribucion_id == aws_cloudfront_distribution.this.id
    error_message = "Las salidas deben dar el bucket y la distribución, que el pipeline usa para subir la web e invalidar la caché."
  }
}

run "prod_usa_la_raiz_de_la_zona" {
  command = plan

  variables {
    entorno     = "prod"
    dominio     = "puriy.andr2116d.online"
    dominio_api = "api.puriy.andr2116d.online"
  }

  assert {
    condition     = aws_cloudfront_distribution.this.aliases == toset(["puriy.andr2116d.online"])
    error_message = "Prod debe responder en la raíz de la zona."
  }
}

run "rechaza_un_entorno_desconocido" {
  command = plan

  variables {
    entorno = "local"
  }

  expect_failures = [var.entorno]
}

run "rechaza_un_dominio_fuera_de_puriy" {
  command = plan

  variables {
    dominio = "otro-dominio.com"
  }

  expect_failures = [var.dominio]
}

run "rechaza_un_waf_que_no_es_de_cloudfront" {
  command = plan

  variables {
    web_acl_arn = "arn:aws:wafv2:sa-east-1:123456789012:regional/webacl/puriy-project-dev-api/00000000-0000-0000-0000-000000000000"
  }

  expect_failures = [var.web_acl_arn]
}

run "la_web_muestra_y_sube_fotos_solo_desde_sus_origenes" {
  command = plan

  variables {
    origenes_imagenes = ["https://d0123456789abc.cloudfront.net"]
    origenes_subida   = ["https://puriy-project-dev-medios-123456789012.s3.sa-east-1.amazonaws.com"]
  }

  assert {
    condition = alltrue([
      for directiva in [
        "img-src 'self' data: https://d0123456789abc.cloudfront.net",
        "connect-src 'self' https://cognito-idp.sa-east-1.amazonaws.com https://puriy-project-dev-medios-123456789012.s3.sa-east-1.amazonaws.com",
      ] : strcontains(one(one(aws_cloudfront_response_headers_policy.this.security_headers_config).content_security_policy).content_security_policy, directiva)
    ])
    error_message = "La CSP debe dejar ver las fotos de CloudFront y subir el original al bucket, y nada más."
  }
}

run "rechaza_un_origen_de_imagenes_sin_https" {
  command = plan

  variables {
    origenes_imagenes = ["http://d0123456789abc.cloudfront.net"]
  }

  expect_failures = [var.origenes_imagenes]
}

run "con_tiempo_real_la_web_puede_abrir_su_websocket" {
  variables {
    configuracion = {
      cognito = {
        region            = "sa-east-1"
        cliente_pasajeros = "pasajeros"
        cliente_personal  = "personal"
      }
      tiempo_real = {
        host    = "abc.appsync-api.sa-east-1.amazonaws.com"
        dominio = "abc.appsync-realtime-api.sa-east-1.amazonaws.com"
      }
    }
  }

  assert {
    condition     = strcontains(one(one(aws_cloudfront_response_headers_policy.this.security_headers_config).content_security_policy).content_security_policy, "wss://abc.appsync-realtime-api.sa-east-1.amazonaws.com")
    error_message = "La política de contenido debe dejar abrir el WebSocket del tiempo real."
  }

  assert {
    condition = jsondecode(aws_s3_object.configuracion.content).tiempoReal == {
      host = "abc.appsync-api.sa-east-1.amazonaws.com"
      url  = "wss://abc.appsync-realtime-api.sa-east-1.amazonaws.com/event/realtime"
    }
    error_message = "config.json debe llevar las direcciones del tiempo real con los nombres que lee la web."
  }
}

run "sin_proteccion_el_bucket_se_borra_con_sus_archivos" {
  command = apply

  variables {
    proteccion_borrado_habilitada = false
  }

  assert {
    condition     = aws_s3_bucket.this.force_destroy
    error_message = "Sin protección, el entorno se destruye cada noche y el bucket debe poder borrarse aunque tenga archivos."
  }
}

run "con_proteccion_el_bucket_con_archivos_no_se_borra" {
  command = apply

  assert {
    condition     = !aws_s3_bucket.this.force_destroy
    error_message = "Con protección, Terraform no debe borrar un bucket que todavía tiene archivos."
  }
}

run "con_desafio_la_web_carga_el_sdk_de_waf" {
  command = apply

  variables {
    configuracion = {
      cognito = {
        region            = "sa-east-1"
        cliente_pasajeros = "cliente-pasajeros"
        cliente_personal  = "cliente-personal"
      }
      desafio = {
        url    = "https://abc123.edge.sdk.awswaf.com/abc123/def456/"
        origen = "https://abc123.edge.sdk.awswaf.com"
      }
    }
  }

  assert {
    condition     = jsondecode(aws_s3_object.configuracion.content).desafio == { url = "https://abc123.edge.sdk.awswaf.com/abc123/def456/" }
    error_message = "config.json debe llevar la dirección del SDK con que la web resuelve el desafío."
  }

  assert {
    condition     = strcontains(one(one(aws_cloudfront_response_headers_policy.this.security_headers_config).content_security_policy).content_security_policy, "script-src 'self' https://abc123.edge.sdk.awswaf.com;")
    error_message = "La CSP debe dejar cargar el script del SDK de WAF y nada más fuera de la web."
  }

  assert {
    condition     = can(regex("connect-src [^;]*https://abc123.edge.sdk.awswaf.com", one(one(aws_cloudfront_response_headers_policy.this.security_headers_config).content_security_policy).content_security_policy))
    error_message = "La CSP debe dejar que el SDK pida su token."
  }
}

run "rechaza_un_sdk_de_desafio_sin_https" {
  command = plan

  variables {
    configuracion = {
      cognito = {
        region            = "sa-east-1"
        cliente_pasajeros = "cliente-pasajeros"
        cliente_personal  = "cliente-personal"
      }
      desafio = {
        url    = "http://abc123.edge.sdk.awswaf.com/abc123/def456/"
        origen = "http://abc123.edge.sdk.awswaf.com"
      }
    }
  }

  expect_failures = [var.configuracion]
}
