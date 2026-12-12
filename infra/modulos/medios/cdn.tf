locals {
  # Política de caché que AWS administra, con el mismo ID en todas las cuentas: guarda cada foto un
  # día y hasta un año si no cambia.
  politica_cache_optimizada = "658327ea-f89d-4fab-a63d-7e88639e58f6"
}

resource "aws_cloudfront_response_headers_policy" "this" {
  name    = local.nombre
  comment = "Cabeceras de seguridad de las fotos de ${local.nombre}."

  security_headers_config {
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

    strict_transport_security {
      access_control_max_age_sec = 31536000
      include_subdomains         = true
      preload                    = true
      override                   = true
    }
  }
}

resource "aws_cloudfront_origin_access_control" "this" {
  name                              = local.nombre
  description                       = "CloudFront firma cada pedido a las fotos de ${local.nombre}."
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
}

# Las fotos se sirven con la dirección que da CloudFront, porque el certificado de un dominio propio
# debe vivir en us-east-1 y solo cambiaría el texto del enlace que la API entrega.
#trivy:ignore:AWS-0010 los pedidos ya quedan en los registros del WAF del entorno
resource "aws_cloudfront_distribution" "this" {
  #checkov:skip=CKV_AWS_68:el WAF es obligatorio y de alcance CloudFront por la validación de web_acl_arn; en el primer despliegue de un entorno su ARN se conoce recién al aplicar y el escaneo del plan lo toma como vacío
  #checkov:skip=CKV_AWS_86:los pedidos ya quedan en los registros del WAF del entorno
  #checkov:skip=CKV_AWS_174:con la dirección de CloudFront no se puede fijar la versión de TLS; sube a la versión moderna al usar un dominio propio
  #checkov:skip=CKV2_AWS_42:las fotos se sirven con la dirección de CloudFront, sin dominio propio ni certificado
  #checkov:skip=CKV_AWS_310:hay un solo origen; si S3 cae, la caché sigue sirviendo las fotos ya pedidas
  #checkov:skip=CKV2_AWS_47:el WAF del módulo proteccion ya usa AWSManagedRulesKnownBadInputsRuleSet, que bloquea Log4j
  #checkov:skip=CKV_AWS_374:Puriy vende pasajes a viajeros de cualquier país, así que no se limita por ubicación
  enabled         = true
  comment         = "Fotos de los buses de ${local.nombre}."
  is_ipv6_enabled = true
  http_version    = "http2and3"
  price_class     = "PriceClass_All"
  web_acl_id      = var.web_acl_arn
  # No hay página de inicio, pero así un pedido a la raíz busca ese archivo, que no existe, en vez de
  # llegar a S3 como un pedido del listado del bucket.
  default_root_object = "index.html"

  origin {
    origin_id                = "fotos"
    domain_name              = aws_s3_bucket.this.bucket_regional_domain_name
    origin_access_control_id = aws_cloudfront_origin_access_control.this.id
  }

  default_cache_behavior {
    target_origin_id           = "fotos"
    allowed_methods            = ["GET", "HEAD"]
    cached_methods             = ["GET", "HEAD"]
    viewer_protocol_policy     = "redirect-to-https"
    compress                   = true
    cache_policy_id            = local.politica_cache_optimizada
    response_headers_policy_id = aws_cloudfront_response_headers_policy.this.id
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }

  tags = {
    Name = local.nombre
  }
}
