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

override_data {
  target = data.aws_iam_openid_connect_provider.github
  values = {
    arn = "arn:aws:iam::123456789012:oidc-provider/token.actions.githubusercontent.com"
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

run "el_rol_de_plan_solo_lee_el_estado_desde_este_repo" {
  command = apply

  assert {
    condition = toset(flatten([
      for condicion in one(data.aws_iam_policy_document.confianza_github["plan"].statement).condition :
      condicion.values if condicion.variable == "token.actions.githubusercontent.com:sub"
      ])) == toset([
      "repo:andr2116d@168318341/puriy@1487153264:ref:refs/heads/dev",
      "repo:andr2116d@168318341/puriy@1487153264:ref:refs/heads/qa",
      "repo:andr2116d@168318341/puriy@1487153264:ref:refs/heads/main",
    ])
    error_message = "El rol de plan solo debe asumirse en push a dev, qa o main de este repo."
  }

  assert {
    condition = alltrue([
      for variable, valor in {
        "token.actions.githubusercontent.com:aud"                 = "sts.amazonaws.com"
        "token.actions.githubusercontent.com:repository_id"       = "1487153264"
        "token.actions.githubusercontent.com:repository_owner_id" = "168318341"
      } :
      anytrue([
        for condicion in one(data.aws_iam_policy_document.confianza_github["plan"].statement).condition :
        condicion.variable == variable && condicion.values == tolist([valor])
      ])
    ])
    error_message = "El rol de plan debe exigir la audiencia de STS y los IDs del repo y de su dueño."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.permisos_plan.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && (
          !contains(["s3:PutObject", "s3:DeleteObject"], accion) ||
          alltrue([for recurso in declaracion.resources : endswith(recurso, ".tflock")])
        )
      ]
    ]))
    error_message = "El rol de plan no debe usar comodines en las acciones ni escribir el estado; solo puede tomar el bloqueo."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.permisos_plan.statement : [
        for recurso in declaracion.resources : recurso != "*"
      ]
    ]))
    error_message = "El rol de plan no debe tener permisos sobre todos los recursos."
  }
}

run "cada_rol_de_despliegue_solo_toca_su_entorno_desde_su_rama" {
  command = apply

  assert {
    condition = alltrue([
      for entorno, rama in { dev = "dev", qa = "qa", prod = "main" } :
      anytrue([
        for condicion in one(data.aws_iam_policy_document.confianza_github["despliegue-${entorno}"].statement).condition :
        condicion.variable == "token.actions.githubusercontent.com:sub" && condicion.values == tolist(["repo:andr2116d@168318341/puriy@1487153264:environment:${entorno}"])
      ]) &&
      anytrue([
        for condicion in one(data.aws_iam_policy_document.confianza_github["despliegue-${entorno}"].statement).condition :
        condicion.variable == "token.actions.githubusercontent.com:ref" && condicion.values == tolist(["refs/heads/${rama}"])
      ])
    ])
    error_message = "Cada rol de despliegue solo debe asumirse desde el environment de su entorno y desde su rama."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.permisos_despliegue[entorno].statement : [
          for recurso in declaracion.resources :
          recurso != "*" && (strcontains(recurso, ":key/") || !strcontains(recurso, "/entornos/") || strcontains(recurso, "/entornos/${entorno}/"))
        ]
      ]
    ]))
    error_message = "Cada rol de despliegue solo debe tocar el estado de su propio entorno."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.permisos_despliegue[entorno].statement : [
          for accion in declaracion.actions : !strcontains(accion, "*")
        ]
      ]
    ]))
    error_message = "Los roles de despliegue no deben usar comodines en las acciones."
  }

  assert {
    condition     = length(aws_iam_role.despliegue) == 3
    error_message = "Debe haber un rol de despliegue por entorno: dev, qa y prod."
  }
}
