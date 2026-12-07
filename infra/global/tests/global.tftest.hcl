mock_provider "aws" {
  # Los ARN y demás valores calculados se inventan desde el plan, así las pruebas pueden revisar las políticas.
  override_during = plan

  # El simulador inventa texto al azar como JSON de las políticas; el provider exige un JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }
}

variables {
  cuenta_id = "123456789012"
}

run "el_estado_queda_cifrado_versionado_y_privado" {
  command = plan

  assert {
    condition     = aws_s3_bucket.estado.bucket == "puriy-project-terraform-estado"
    error_message = "El bucket del estado debe llamarse puriy-project-terraform-estado, que es el que usan los backends."
  }

  assert {
    condition     = aws_s3_bucket_versioning.estado.versioning_configuration[0].status == "Enabled"
    error_message = "El estado debe tener versionado para poder volver a una versión anterior."
  }

  assert {
    condition = alltrue([
      aws_s3_bucket_public_access_block.estado.block_public_acls,
      aws_s3_bucket_public_access_block.estado.block_public_policy,
      aws_s3_bucket_public_access_block.estado.ignore_public_acls,
      aws_s3_bucket_public_access_block.estado.restrict_public_buckets,
    ])
    error_message = "El bucket del estado debe bloquear todo acceso público."
  }

  assert {
    condition     = one(one(aws_s3_bucket_server_side_encryption_configuration.estado.rule).apply_server_side_encryption_by_default).sse_algorithm == "aws:kms"
    error_message = "El estado debe cifrarse con la llave KMS propia."
  }

  assert {
    condition     = aws_kms_key.estado.enable_key_rotation
    error_message = "La llave del estado debe rotar sola."
  }

  assert {
    condition     = aws_kms_alias.estado.name == "alias/puriy-project-terraform-estado"
    error_message = "El alias de la llave debe ser el que usan los backends."
  }

  assert {
    condition     = one(aws_s3_bucket_ownership_controls.estado.rule).object_ownership == "BucketOwnerEnforced"
    error_message = "El bucket debe ser dueño de todos sus objetos, sin ACL."
  }
}

run "el_estado_solo_acepta_tls_y_limpia_versiones_viejas" {
  command = plan

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.bucket_estado.statement :
      declaracion.effect == "Deny" && anytrue([
        for condicion in declaracion.condition :
        condicion.variable == "aws:SecureTransport" && condicion.values == tolist(["false"])
      ])
    ])
    error_message = "El bucket del estado debe rechazar cualquier acceso sin TLS."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.bucket_estado.statement :
      declaracion.effect == "Deny" && anytrue([
        for condicion in declaracion.condition :
        condicion.test == "NumericLessThan" && condicion.variable == "s3:TlsVersion" && condicion.values == tolist(["1.2"])
      ])
    ])
    error_message = "El bucket del estado debe rechazar conexiones con TLS menor a 1.2."
  }

  assert {
    condition     = one(one(aws_s3_bucket_lifecycle_configuration.estado.rule).noncurrent_version_expiration).noncurrent_days == 90
    error_message = "Las versiones viejas del estado deben borrarse a los 90 días."
  }
}
