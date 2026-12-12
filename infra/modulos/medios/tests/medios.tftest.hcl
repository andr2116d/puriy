# Con el provider simulado, apply no crea nada en AWS: solo inventa los ID para poder compararlos.
mock_provider "aws" {
  # El simulador inventa texto al azar como JSON de las políticas; el provider exige un JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  mock_data "aws_region" {
    defaults = {
      region = "sa-east-1"
    }
  }

  mock_data "aws_caller_identity" {
    defaults = {
      account_id = "123456789012"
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
      arn                         = "arn:aws:s3:::puriy-project-dev-medios"
      bucket_regional_domain_name = "puriy-project-dev-medios.s3.sa-east-1.amazonaws.com"
    }
  }

  mock_resource "aws_cloudfront_distribution" {
    defaults = {
      arn         = "arn:aws:cloudfront::123456789012:distribution/E0123456789ABC"
      domain_name = "d0123456789abc.cloudfront.net"
    }
  }
}

variables {
  proyecto                      = "puriy-project"
  entorno                       = "dev"
  web_acl_arn                   = "arn:aws:wafv2:us-east-1:123456789012:global/webacl/puriy-project-dev-web/00000000-0000-0000-0000-000000000000"
  funcion_redimensionar_arn     = "arn:aws:lambda:sa-east-1:123456789012:function:puriy-project-dev-redimensionar-foto"
  origenes_permitidos           = ["https://dev.puriy.andr2116d.online"]
  proteccion_borrado_habilitada = true
}

run "las_fotos_quedan_en_un_bucket_privado_cifrado_y_versionado" {
  command = apply

  assert {
    condition     = aws_s3_bucket.this.bucket == "puriy-project-dev-medios-123456789012" && aws_s3_bucket_versioning.this.versioning_configuration[0].status == "Enabled"
    error_message = "El bucket debe llamarse con el prefijo del entorno y la cuenta, porque su nombre es único en todo AWS, y guardar versiones para recuperar una foto pisada."
  }

  assert {
    condition = alltrue([
      aws_s3_bucket_public_access_block.this.block_public_acls,
      aws_s3_bucket_public_access_block.this.block_public_policy,
      aws_s3_bucket_public_access_block.this.ignore_public_acls,
      aws_s3_bucket_public_access_block.this.restrict_public_buckets,
    ])
    error_message = "El bucket debe bloquear todo acceso público: las fotos solo salen por CloudFront."
  }

  assert {
    condition     = one(one(aws_s3_bucket_server_side_encryption_configuration.this.rule).apply_server_side_encryption_by_default).kms_master_key_id == aws_kms_key.this.arn && aws_kms_key.this.enable_key_rotation
    error_message = "Las fotos deben cifrarse con la llave del módulo, que rota sola."
  }

  assert {
    condition     = one(aws_s3_bucket_ownership_controls.this.rule).object_ownership == "BucketOwnerEnforced"
    error_message = "El bucket debe ser dueño de sus objetos, sin ACL."
  }
}

run "cloudfront_solo_lee_los_tamanios" {
  command = apply

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.bucket.statement :
      declaracion.effect != "Deny" && declaracion.actions == toset(["s3:GetObject"]) && declaracion.resources == toset(["arn:aws:s3:::puriy-project-dev-medios/fotos/*"])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "AWS:SourceArn" && condicion.values == tolist([aws_cloudfront_distribution.this.arn])])
    ])
    error_message = "Solo la distribución del módulo debe leer las fotos, y solo las de fotos/: los originales no se publican."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.bucket.statement :
      declaracion.effect == "Deny" && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:SecureTransport" && condicion.values == tolist(["false"])])
    ])
    error_message = "El bucket debe rechazar cualquier acceso sin TLS."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.llave.statement :
      declaracion.actions == toset(["kms:Decrypt"]) && anytrue([for condicion in declaracion.condition : condicion.variable == "AWS:SourceArn" && condicion.values == tolist([aws_cloudfront_distribution.this.arn])])
    ])
    error_message = "CloudFront solo debe poder descifrar las fotos desde la distribución del módulo."
  }
}

run "la_distribucion_sirve_las_fotos_con_https_cache_y_waf" {
  command = apply

  assert {
    condition     = one(aws_cloudfront_distribution.this.default_cache_behavior).viewer_protocol_policy == "redirect-to-https" && one(aws_cloudfront_distribution.this.default_cache_behavior).allowed_methods == toset(["GET", "HEAD"])
    error_message = "La distribución solo debe servir fotos por HTTPS y aceptar lecturas."
  }

  assert {
    condition     = one(aws_cloudfront_distribution.this.default_cache_behavior).cache_policy_id == "658327ea-f89d-4fab-a63d-7e88639e58f6"
    error_message = "Las fotos deben quedar en la caché por días, con la política CachingOptimized de AWS."
  }

  assert {
    condition     = one(aws_cloudfront_distribution.this.default_cache_behavior).response_headers_policy_id == aws_cloudfront_response_headers_policy.this.id && one(one(aws_cloudfront_response_headers_policy.this.security_headers_config).strict_transport_security).access_control_max_age_sec == 31536000
    error_message = "Cada foto debe salir con las cabeceras de seguridad, entre ellas HSTS por un año."
  }

  assert {
    condition     = aws_cloudfront_distribution.this.web_acl_id == var.web_acl_arn
    error_message = "La distribución debe pasar por el WAF del entorno."
  }

  assert {
    condition     = aws_cloudfront_distribution.this.default_root_object == "index.html"
    error_message = "La raíz debe pedir un archivo fijo, así nunca llega a S3 como pedido del listado del bucket."
  }

  assert {
    condition     = aws_cloudfront_origin_access_control.this.signing_behavior == "always" && aws_cloudfront_origin_access_control.this.origin_access_control_origin_type == "s3"
    error_message = "CloudFront debe firmar cada pedido a S3, porque el bucket no acepta lecturas anónimas."
  }
}

run "solo_una_foto_original_dispara_la_funcion" {
  command = apply

  assert {
    condition     = one(aws_s3_bucket_notification.this.lambda_function).filter_prefix == "originales/" && one(aws_s3_bucket_notification.this.lambda_function).lambda_function_arn == var.funcion_redimensionar_arn
    error_message = "Solo las fotos que llegan a originales/ deben disparar la función; si también la dispararan sus tamaños, se llamaría a sí misma sin fin."
  }

  assert {
    condition     = aws_lambda_permission.s3.principal == "s3.amazonaws.com" && aws_lambda_permission.s3.source_arn == aws_s3_bucket.this.arn && aws_lambda_permission.s3.source_account == "123456789012"
    error_message = "Solo el bucket del módulo, en esta cuenta, debe poder invocar la función."
  }
}

run "la_web_solo_sube_fotos_desde_sus_origenes" {
  command = apply

  assert {
    condition     = one(aws_s3_bucket_cors_configuration.this.cors_rule).allowed_methods == toset(["PUT"]) && one(aws_s3_bucket_cors_configuration.this.cors_rule).allowed_origins == toset(var.origenes_permitidos)
    error_message = "El navegador solo debe poder subir fotos, y solo desde la web del entorno."
  }
}

run "rechaza_origenes_sin_https" {
  command = plan

  variables {
    origenes_permitidos = ["http://dev.puriy.andr2116d.online"]
  }

  expect_failures = [var.origenes_permitidos]
}

run "entrega_lo_que_usan_la_api_y_la_funcion" {
  command = apply

  assert {
    condition     = output.bucket_id == aws_s3_bucket.this.id && output.distribucion_domain_name == "d0123456789abc.cloudfront.net" && output.llave_arn == aws_kms_key.this.arn
    error_message = "El módulo debe entregar el bucket, la dirección de las fotos y la llave, que usan la API y la función."
  }
}

run "entrega_los_permisos_exactos_de_la_funcion" {
  command = apply

  assert {
    condition     = output.permisos_redimensionar_json == data.aws_iam_policy_document.redimensionar.json
    error_message = "El módulo debe entregar los permisos de la función como política, que es lo que pide el módulo funcion."
  }

  assert {
    condition = [for d in data.aws_iam_policy_document.redimensionar.statement : { sid = d.sid, actions = d.actions, resources = d.resources }] == [
      { sid = "LeerLasFotosOriginales", actions = toset(["s3:GetObject"]), resources = toset(["arn:aws:s3:::puriy-project-dev-medios/originales/*"]) },
      { sid = "GuardarLosTamanios", actions = toset(["s3:PutObject"]), resources = toset(["arn:aws:s3:::puriy-project-dev-medios/fotos/*"]) },
      { sid = "UsarLaLlaveDeLasFotos", actions = toset(["kms:Decrypt", "kms:GenerateDataKey"]), resources = toset([aws_kms_key.this.arn]) },
    ]
    error_message = "La función solo debe poder leer los originales, escribir en fotos/ y usar la llave del bucket."
  }

  assert {
    condition = anytrue([
      for d in data.aws_iam_policy_document.redimensionar.statement :
      d.sid == "UsarLaLlaveDeLasFotos" && anytrue([for c in d.condition : c.variable == "kms:ViaService" && toset(c.values) == toset(["s3.sa-east-1.amazonaws.com"])])
    ])
    error_message = "La función solo debe usar la llave de las fotos a través de S3."
  }
}

run "la_api_solo_sube_originales" {
  command = apply

  variables {
    rol_subida_name = "puriy-project-dev-api-tarea"
  }

  assert {
    condition     = aws_iam_role_policy.subida[0].role == "puriy-project-dev-api-tarea"
    error_message = "El rol que firma las subidas debe recibir el permiso de subir fotos."
  }

  assert {
    condition = anytrue([
      for d in data.aws_iam_policy_document.subida.statement :
      d.actions == toset(["s3:PutObject"]) && d.resources == toset(["${aws_s3_bucket.this.arn}/originales/*"])
    ])
    error_message = "La API solo debe poder subir fotos dentro de originales/: nunca tocar los tamaños publicados."
  }

  assert {
    condition = anytrue([
      for d in data.aws_iam_policy_document.subida.statement :
      d.actions == toset(["kms:GenerateDataKey"]) && d.resources == toset([aws_kms_key.this.arn]) && anytrue([
        for c in d.condition : c.variable == "kms:ViaService" && toset(c.values) == toset(["s3.sa-east-1.amazonaws.com"])
      ])
    ])
    error_message = "La API solo debe usar la llave de las fotos para cifrar lo que sube a través de S3."
  }

  assert {
    condition     = length(flatten([for d in data.aws_iam_policy_document.subida.statement : d.actions])) == 2
    error_message = "La API no debe recibir más permisos sobre las fotos que subir originales."
  }
}

run "sin_rol_de_subida_no_da_permisos" {
  command = apply

  assert {
    condition     = length(aws_iam_role_policy.subida) == 0
    error_message = "Sin un rol que firme las subidas, como en local, no se agrega ningún permiso."
  }
}

run "entrega_los_origenes_que_la_web_debe_permitir" {
  command = apply

  assert {
    condition     = output.origen_fotos == "https://d0123456789abc.cloudfront.net"
    error_message = "La web debe poder mostrar las fotos desde la dirección de CloudFront."
  }

  assert {
    condition     = output.origen_subida == "https://${aws_s3_bucket.this.id}.s3.sa-east-1.amazonaws.com"
    error_message = "La web debe poder subir el original al bucket con el enlace firmado, que apunta al bucket en su región."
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

run "rechaza_un_waf_regional_que_cloudfront_no_acepta" {
  command = plan

  variables {
    web_acl_arn = "arn:aws:wafv2:sa-east-1:123456789012:regional/webacl/puriy-project-dev-regional/00000000-0000-0000-0000-000000000000"
  }

  expect_failures = [var.web_acl_arn]
}
