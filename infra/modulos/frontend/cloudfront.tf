# CloudFront solo acepta certificados de us-east-1, aunque el resto de Puriy viva en São Paulo.
resource "aws_acm_certificate" "this" {
  region = "us-east-1"

  domain_name       = var.dominio
  validation_method = "DNS"

  tags = {
    Name = var.dominio
  }

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_route53_record" "validacion" {
  zone_id         = var.zona_id
  name            = one(aws_acm_certificate.this.domain_validation_options).resource_record_name
  type            = one(aws_acm_certificate.this.domain_validation_options).resource_record_type
  records         = [one(aws_acm_certificate.this.domain_validation_options).resource_record_value]
  ttl             = 300
  allow_overwrite = true
}

resource "aws_acm_certificate_validation" "this" {
  region = "us-east-1"

  certificate_arn         = aws_acm_certificate.this.arn
  validation_record_fqdns = [aws_route53_record.validacion.fqdn]
}

resource "aws_cloudfront_origin_access_control" "this" {
  name                              = "${local.nombre}-web"
  description                       = "CloudFront firma cada pedido al bucket de la web de ${local.nombre}."
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
}

# Con el VPC origin, CloudFront llega al balanceador interno por la red de AWS: el balanceador no
# tiene IP pública y nadie se salta el WAF yendo directo a él.
resource "aws_cloudfront_vpc_origin" "this" {
  vpc_origin_endpoint_config {
    name                   = "${local.nombre}-api"
    arn                    = var.balanceador_arn
    http_port              = 80
    https_port             = 443
    origin_protocol_policy = "https-only"

    origin_ssl_protocols {
      items    = ["TLSv1.2"]
      quantity = 1
    }
  }

  tags = {
    Name = "${local.nombre}-api"
  }
}

# CloudFront crea este grupo en la VPC al crear el VPC origin; dejarlo entrar al balanceador es más
# estricto que abrirlo a todas las direcciones de CloudFront, porque solo pasan las distribuciones
# de esta cuenta.
data "aws_security_group" "cloudfront" {
  vpc_id = var.vpc_id

  filter {
    name   = "group-name"
    values = ["CloudFront-VPCOrigins-Service-SG"]
  }

  depends_on = [aws_cloudfront_vpc_origin.this]
}

# Las rutas de la web, como /mis-viajes, no son archivos: se responde index.html y el ruteador de
# Vue decide qué mostrar.
resource "aws_cloudfront_function" "spa" {
  name    = "${local.nombre}-spa"
  comment = "Devuelve index.html en las rutas de la web que no son archivos."
  runtime = "cloudfront-js-2.0"
  publish = true
  code    = <<-EOT
    function handler(event) {
      var request = event.request;
      var ultimo = request.uri.split('/').pop();
      if (ultimo.indexOf('.') === -1) {
        request.uri = '/index.html';
      }
      return request;
    }
  EOT
}

resource "aws_cloudfront_response_headers_policy" "this" {
  name    = "${local.nombre}-seguridad"
  comment = "Cabeceras de seguridad de la web y la API de ${local.nombre}."

  security_headers_config {
    strict_transport_security {
      access_control_max_age_sec = 31536000
      include_subdomains         = true
      preload                    = true
      override                   = true
    }

    content_type_options {
      override = true
    }

    frame_options {
      frame_option = "DENY"
      override     = true
    }

    referrer_policy {
      referrer_policy = "strict-origin-when-cross-origin"
      override        = true
    }

    # La web solo habla con su propia API, con Cognito, con su tiempo real y con los orígenes que
    # recibe, como el bucket donde sube las fotos o el SDK de WAF; cualquier otro origen se bloquea.
    content_security_policy {
      content_security_policy = join("; ", [
        "default-src 'self'",
        join(" ", concat(
          ["connect-src 'self' https://cognito-idp.${var.configuracion.cognito.region}.amazonaws.com"],
          [for tiempo_real in var.configuracion.tiempo_real[*] : "wss://${tiempo_real.dominio}"],
          var.origenes_subida,
          var.configuracion.desafio[*].origen,
        )),
        join(" ", concat(["img-src 'self' data:"], var.origenes_imagenes)),
        "style-src 'self' 'unsafe-inline'",
        join(" ", concat(["script-src 'self'"], var.configuracion.desafio[*].origen)),
        "frame-ancestors 'none'",
        "base-uri 'self'",
        "form-action 'self'",
        "object-src 'none'",
      ])
      override = true
    }
  }
}

data "aws_cloudfront_cache_policy" "optimizada" {
  name = "Managed-CachingOptimized"
}

data "aws_cloudfront_cache_policy" "sin_cache" {
  name = "Managed-CachingDisabled"
}

# La lista de ciudades es la misma para todos y cambia muy poco: CloudFront la guarda una hora y
# casi ningún pedido llega a la API, aun en un feriado.
resource "aws_cloudfront_cache_policy" "ciudades" {
  name        = "${local.nombre}-ciudades"
  comment     = "Guarda una hora la lista de ciudades de ${local.nombre}."
  min_ttl     = 0
  default_ttl = 3600
  max_ttl     = 3600

  parameters_in_cache_key_and_forwarded_to_origin {
    enable_accept_encoding_brotli = true
    enable_accept_encoding_gzip   = true

    cookies_config {
      cookie_behavior = "none"
    }

    headers_config {
      header_behavior = "none"
    }

    query_strings_config {
      query_string_behavior = "none"
    }
  }
}

# Pasa a la API todo lo del pedido menos el Host, que debe ser el del certificado del balanceador.
data "aws_cloudfront_origin_request_policy" "api" {
  name = "Managed-AllViewerExceptHostHeader"
}

#trivy:ignore:AWS-0010 cada pedido ya queda en los registros del WAF, que pasan por la misma distribución
resource "aws_cloudfront_distribution" "this" {
  #checkov:skip=CKV2_AWS_47:el WAF del módulo proteccion ya usa AWSManagedRulesKnownBadInputsRuleSet, que cubre Log4j; Checkov no lo ve porque llega como variable
  #checkov:skip=CKV_AWS_86:cada pedido ya queda en los registros del WAF, que pasan por la misma distribución
  #checkov:skip=CKV_AWS_374:los pasajeros pueden comprar desde fuera del Perú, así que no se limita por país
  #checkov:skip=CKV_AWS_310:la web y la API tienen un solo origen cada una; la caída de una zona la cubren el balanceador y ECS
  #checkov:skip=CKV_AWS_68:el WAF es obligatorio y de alcance CloudFront por la validación de web_acl_arn; en el primer despliegue de un entorno su ARN se conoce recién al aplicar y el escaneo del plan lo toma como vacío
  enabled             = true
  is_ipv6_enabled     = true
  http_version        = "http2and3"
  comment             = "Web y API de ${local.nombre}."
  aliases             = [var.dominio]
  default_root_object = "index.html"
  web_acl_id          = var.web_acl_arn
  price_class         = "PriceClass_All"

  origin {
    origin_id                = "web"
    domain_name              = aws_s3_bucket.this.bucket_regional_domain_name
    origin_access_control_id = aws_cloudfront_origin_access_control.this.id
  }

  origin {
    origin_id   = "api"
    domain_name = var.dominio_api

    vpc_origin_config {
      vpc_origin_id            = aws_cloudfront_vpc_origin.this.id
      origin_keepalive_timeout = 5
      origin_read_timeout      = 30
    }
  }

  default_cache_behavior {
    target_origin_id           = "web"
    viewer_protocol_policy     = "redirect-to-https"
    allowed_methods            = ["GET", "HEAD", "OPTIONS"]
    cached_methods             = ["GET", "HEAD"]
    compress                   = true
    cache_policy_id            = data.aws_cloudfront_cache_policy.optimizada.id
    response_headers_policy_id = aws_cloudfront_response_headers_policy.this.id

    function_association {
      event_type   = "viewer-request"
      function_arn = aws_cloudfront_function.spa.arn
    }
  }

  # Va antes que /api/* porque CloudFront usa el primer patrón que coincide.
  ordered_cache_behavior {
    path_pattern               = "/api/ciudades"
    target_origin_id           = "api"
    viewer_protocol_policy     = "https-only"
    allowed_methods            = ["GET", "HEAD"]
    cached_methods             = ["GET", "HEAD"]
    compress                   = true
    cache_policy_id            = aws_cloudfront_cache_policy.ciudades.id
    origin_request_policy_id   = data.aws_cloudfront_origin_request_policy.api.id
    response_headers_policy_id = aws_cloudfront_response_headers_policy.this.id
  }

  ordered_cache_behavior {
    path_pattern               = "/api/*"
    target_origin_id           = "api"
    viewer_protocol_policy     = "https-only"
    allowed_methods            = ["GET", "HEAD", "OPTIONS", "PUT", "POST", "PATCH", "DELETE"]
    cached_methods             = ["GET", "HEAD"]
    compress                   = true
    cache_policy_id            = data.aws_cloudfront_cache_policy.sin_cache.id
    origin_request_policy_id   = data.aws_cloudfront_origin_request_policy.api.id
    response_headers_policy_id = aws_cloudfront_response_headers_policy.this.id
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  viewer_certificate {
    acm_certificate_arn      = aws_acm_certificate_validation.this.certificate_arn
    ssl_support_method       = "sni-only"
    minimum_protocol_version = "TLSv1.2_2021"
  }

  tags = {
    Name = "${local.nombre}-web"
  }
}

resource "aws_route53_record" "web" {
  for_each = toset(["A", "AAAA"])

  zone_id = var.zona_id
  name    = var.dominio
  type    = each.key

  alias {
    name                   = aws_cloudfront_distribution.this.domain_name
    zone_id                = aws_cloudfront_distribution.this.hosted_zone_id
    evaluate_target_health = false
  }
}
