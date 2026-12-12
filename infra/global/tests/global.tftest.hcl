mock_provider "aws" {
  # El provider revisa que el ARN de una política sea un ARN de verdad.
  mock_resource "aws_iam_policy" {
    defaults = {
      arn = "arn:aws:iam::123456789012:policy/puriy-project-github-red"
    }
  }

  # El simulador inventa texto al azar como JSON de las políticas; el provider exige un JSON válido.
  # El grupo de logs revisa que su llave sea un ARN de verdad.
  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:us-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_backup_vault" {
    defaults = {
      arn = "arn:aws:backup:us-east-1:123456789012:backup-vault:puriy-project-prod-respaldo-copia"
    }
  }

  mock_resource "aws_iam_role" {
    defaults = {
      arn = "arn:aws:iam::123456789012:role/puriy-project-prod-respaldo"
    }
  }

  mock_resource "aws_cloudwatch_log_group" {
    defaults = {
      arn = "arn:aws:logs:us-east-1:123456789012:log-group:/aws/route53/puriy.andr2116d.online"
    }
  }

  mock_data "aws_iam_policy_document" {
    defaults = {
      json          = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
      minified_json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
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

run "el_plan_solo_lee_la_red" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_red.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^[a-z0-9-]+:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura de la red solo debe tener acciones Describe, Get o List, sin comodines."
  }

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.lectura_red.statement :
      !contains(declaracion.resources, "*") || contains(["DescribirLaRed", "ListarAliasDeLlaves"], declaracion.sid)
    ])
    error_message = "Solo las acciones que AWS no deja limitar por recurso pueden usar todos los recursos."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.lectura_red.statement :
      contains(declaracion.actions, "route53resolver:ListFirewallConfigs")
    ])
    error_message = "La lectura de la red debe poder listar la configuración del filtro de DNS, porque Terraform la lee así."
  }
}

run "cada_despliegue_solo_crea_y_cambia_la_red_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in concat(data.aws_iam_policy_document.escritura_red[entorno].statement, data.aws_iam_policy_document.escritura_red_servicios[entorno].statement) : [
          for accion in declaracion.actions : !strcontains(accion, "*")
        ]
      ]
    ]))
    error_message = "La escritura de la red no debe usar comodines en las acciones."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_red[entorno].statement :
        anytrue([
          for condicion in declaracion.condition :
          endswith(condicion.variable, "/Entorno") && condicion.values == tolist([entorno])
        ]) if startswith(declaracion.sid, "Ec2") && !contains(["Ec2SoltarIpsAlDestruirElEntorno", "Ec2BorrarInterfacesDeLambdaAlDestruirElEntorno"], declaracion.sid)
      ]
    ]))
    error_message = "Cada cambio de EC2 debe exigir la etiqueta Entorno del propio entorno, salvo soltar las IP y borrar las interfaces de Lambda al destruir dev o qa, que no llevan esa etiqueta."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_red_servicios[entorno].statement : [
          for recurso in declaracion.resources :
          strcontains(recurso, "puriy-project-${entorno}-") || strcontains(recurso, "/puriy-project/${entorno}/")
        ] if contains(["RolesDelEntorno", "PasarRolesAlRegistroDeTrafico", "LogsDelEntorno", "AliasDelEntorno"], declaracion.sid)
      ]
    ]))
    error_message = "Los roles, los logs y los alias solo deben tocarse con el prefijo del propio entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] :
      anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_red_servicios[entorno].statement :
        declaracion.actions == toset(["iam:PassRole"]) && anytrue([
          for condicion in declaracion.condition :
          condicion.variable == "iam:PassedToService" && condicion.values == tolist(["vpc-flow-logs.amazonaws.com"])
        ])
      ])
    ])
    error_message = "Los roles solo deben pasarse al servicio de registros del tráfico."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_red_servicios[entorno].statement :
        declaracion.actions == toset(["kms:TagResource"])
        && anytrue([for condicion in declaracion.condition : condicion.test == "StringEqualsIfExists" && condicion.variable == "aws:ResourceTag/Entorno" && condicion.values == tolist([entorno])])
        && anytrue([for condicion in declaracion.condition : condicion.test == "StringEquals" && condicion.variable == "aws:RequestTag/Entorno" && condicion.values == tolist([entorno])])
        if contains(declaracion.actions, "kms:TagResource") && declaracion.resources == toset(["*"])
      ]
    ]))
    error_message = "Etiquetar sin recurso solo debe valer para llaves sin etiqueta de entorno o ya del entorno, así una llave de otro entorno no puede pasar a este."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_red_servicios[entorno].statement :
        !anytrue([for condicion in declaracion.condition : condicion.variable == "aws:ResourceTag/Entorno"])
        if contains(declaracion.actions, "kms:CreateKey")
      ]
    ]))
    error_message = "Crear una llave no debe exigir nada sobre la etiqueta del recurso: KMS la evalúa con las mismas etiquetas que se le ponen al crearla, y con la condición Null el pipeline no puede crear ninguna."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        length(data.aws_iam_policy_document.escritura_red[entorno].statement) > 0,
        alltrue([for declaracion in data.aws_iam_policy_document.escritura_red[entorno].statement : startswith(declaracion.sid, "Ec2")]),
      ]
    ]))
    error_message = "La política de la VPC solo debe tener permisos de EC2; el resto va en la de servicios."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] :
      anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_red[entorno].statement :
        toset(["ec2:AuthorizeSecurityGroupEgress", "ec2:AuthorizeSecurityGroupIngress"]) == toset([for accion in declaracion.actions : accion if startswith(accion, "ec2:Authorize")])
        && declaracion.resources == toset(["arn:aws:ec2:sa-east-1:123456789012:security-group-rule/*"])
        && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:RequestTag/Entorno" && condicion.values == tolist([entorno])])
      ])
    ])
    error_message = "Cada despliegue debe poder crear reglas de entrada y salida que nazcan con la etiqueta de su entorno."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_red[entorno].statement :
        anytrue([for condicion in declaracion.condition : condicion.variable == "aws:ResourceTag/Entorno" && condicion.values == tolist([entorno])])
        if contains(declaracion.resources, "arn:aws:ec2:sa-east-1:123456789012:security-group/*") && anytrue([for accion in declaracion.actions : startswith(accion, "ec2:Authorize")])
      ]
    ]))
    error_message = "Abrir una regla en un grupo de seguridad solo debe valer si el grupo ya es del entorno, así dev no abre nada en un grupo de prod."
  }
}

run "el_plan_solo_lee_la_base_de_datos" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_base_datos.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^[a-z0-9-]+:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura de la base solo debe tener acciones Describe, Get o List, sin comodines."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_base_datos.statement : [
        for recurso in declaracion.resources : startswith(recurso, "arn:aws:rds:sa-east-1:123456789012:")
      ]
    ]))
    error_message = "La lectura de la base solo debe tocar RDS de esta cuenta y esta región."
  }

}

run "cada_despliegue_solo_toca_la_base_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_base_datos[entorno].statement : [
          for accion in declaracion.actions : !strcontains(accion, "*")
        ]
      ]
    ]))
    error_message = "La escritura de la base no debe usar comodines en las acciones."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_base_datos[entorno].statement : [
          for recurso in declaracion.resources :
          strcontains(recurso, "puriy-project-${entorno}") || strcontains(recurso, ":og:default:")
        ] if contains(["BaseDelEntorno", "LogsDeLaBase", "PasarLosRolesARds"], declaracion.sid)
      ]
    ]))
    error_message = "La base, sus logs y su rol solo deben tocarse con el nombre del propio entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] :
      anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_base_datos[entorno].statement :
        declaracion.actions == toset(["iam:PassRole"]) &&
        declaracion.resources == toset(["arn:aws:iam::123456789012:role/puriy-project-${entorno}-base-datos-monitoreo", "arn:aws:iam::123456789012:role/puriy-project-${entorno}-base-datos-proxy"]) &&
        anytrue([
          for condicion in declaracion.condition :
          condicion.variable == "iam:PassedToService" && condicion.values == tolist(["rds.amazonaws.com"])
        ])
      ])
    ])
    error_message = "Solo los roles de monitoreo y del proxy del entorno deben pasarse, y solo a RDS, que es quien los recibe."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_base_datos[entorno].statement : [
          anytrue([for condicion in declaracion.condition : condicion.variable == "aws:ResourceTag/Entorno" && condicion.values == tolist([entorno])]),
          anytrue([for condicion in declaracion.condition : condicion.variable == "kms:ViaService"]),
        ] if declaracion.sid == "UsarLaLlaveDesdeRds"
      ]
    ]))
    error_message = "La llave solo debe usarse a través de RDS o Secrets Manager, y solo la del propio entorno."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_base_datos[entorno].statement : [
          alltrue([for recurso in declaracion.resources : strcontains(recurso, ":secret:rds!")]),
          anytrue([for condicion in declaracion.condition : condicion.variable == "aws:CalledVia" && condicion.values == tolist(["rds.amazonaws.com"])]),
        ] if declaracion.sid == "SecretoQueCreaRds"
      ]
    ]))
    error_message = "Los secretos solo deben crearse a través de RDS y con el nombre que él les pone."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_base_datos) == 3
    error_message = "Cada despliegue debe tener la escritura de la base de su propio entorno."
  }
}

run "ningun_rol_se_pasa_sin_decir_a_que_servicio" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in concat(data.aws_iam_policy_document.escritura_red_servicios[entorno].statement, data.aws_iam_policy_document.escritura_base_datos[entorno].statement, data.aws_iam_policy_document.escritura_api[entorno].statement, data.aws_iam_policy_document.escritura_funciones[entorno].statement) :
        anytrue([
          for condicion in declaracion.condition :
          condicion.variable == "iam:PassedToService" && length(condicion.values) == 1 && !strcontains(condicion.values[0], "*")
        ]) if contains(declaracion.actions, "iam:PassRole")
      ]
    ]))
    error_message = "Cada rol que pasa el pipeline debe ir a un solo servicio, nombrado sin comodines; si no, podría pasarse a cualquiera."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in concat(data.aws_iam_policy_document.escritura_red_servicios[entorno].statement, data.aws_iam_policy_document.escritura_base_datos[entorno].statement, data.aws_iam_policy_document.escritura_api[entorno].statement, data.aws_iam_policy_document.escritura_funciones[entorno].statement) :
        declaracion.actions == toset(["iam:PassRole"]) if contains(declaracion.actions, "iam:PassRole")
      ]
    ]))
    error_message = "PassRole debe ir en su propia declaración, para que su condición no limite ni afloje otras acciones."
  }
}
run "el_plan_solo_lee_las_cuentas" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_identidad.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^cognito-idp:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura de las cuentas solo debe tener acciones Describe, Get o List de Cognito, sin comodines."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_identidad.statement : [
        for recurso in declaracion.resources : recurso == "arn:aws:cognito-idp:sa-east-1:123456789012:userpool/*"
      ]
    ]))
    error_message = "La lectura de las cuentas solo debe tocar Cognito de esta cuenta y esta región."
  }

}

run "cada_despliegue_solo_toca_las_cuentas_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_identidad[entorno].statement : [
          for accion in declaracion.actions : startswith(accion, "cognito-idp:") && !strcontains(accion, "*")
        ]
      ]
    ]))
    error_message = "La escritura de las cuentas solo debe tener acciones de Cognito, sin comodines."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_identidad[entorno].statement : [
          anytrue([
            for condicion in declaracion.condition :
            contains(["aws:RequestTag/Entorno", "aws:ResourceTag/Entorno"], condicion.variable) && condicion.values == tolist([entorno])
          ])
        ]
      ]
    ]))
    error_message = "Cada despliegue solo debe crear o cambiar cuentas con la etiqueta de su propio entorno."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_identidad[entorno].statement :
        declaracion.resources == toset(["*"]) ? declaracion.actions == toset(["cognito-idp:CreateUserPool"]) : true
      ]
    ]))
    error_message = "Solo crear un grupo de usuarios puede ir sin recurso, porque AWS no lo permite limitar."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_identidad) == 3
    error_message = "Cada despliegue debe tener la escritura de las cuentas de su propio entorno."
  }
}

run "el_plan_solo_lee_el_waf" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_proteccion.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^[a-z0-9-]+:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura del WAF solo debe tener acciones Describe, Get o List, sin comodines."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_proteccion.statement : [
        for recurso in declaracion.resources : strcontains(recurso, ":us-east-1:123456789012:")
      ]
    ]))
    error_message = "La lectura del WAF solo debe tocar us-east-1 de esta cuenta."
  }

}

run "cada_despliegue_solo_toca_el_waf_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_proteccion[entorno].statement : [
          for accion in declaracion.actions : !strcontains(accion, "*")
        ]
      ]
    ]))
    error_message = "La escritura del WAF no debe usar comodines en las acciones."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_proteccion[entorno].statement : [
          for recurso in declaracion.resources : strcontains(recurso, "puriy-project-${entorno}")
        ] if contains(["WafDelEntorno", "LogsDelWaf", "AliasDelWaf"], declaracion.sid)
      ]
    ]))
    error_message = "El WAF, sus logs y el alias de su llave solo deben tocarse con el nombre del propio entorno."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_proteccion[entorno].statement :
        anytrue([
          for condicion in declaracion.condition :
          contains(["aws:RequestTag/Entorno", "aws:ResourceTag/Entorno"], condicion.variable) && condicion.values == tolist([entorno])
        ]) if contains(["CrearLlaveDelWafConSuEtiqueta", "LlaveDelWaf"], declaracion.sid)
      ]
    ]))
    error_message = "La llave de los registros solo debe crearse o cambiarse con la etiqueta del propio entorno."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_proteccion[entorno].statement :
        declaracion.actions == toset(["kms:TagResource"])
        && anytrue([for condicion in declaracion.condition : condicion.test == "StringEqualsIfExists" && condicion.variable == "aws:ResourceTag/Entorno" && condicion.values == tolist([entorno])])
        && anytrue([for condicion in declaracion.condition : condicion.test == "StringEquals" && condicion.variable == "aws:RequestTag/Entorno" && condicion.values == tolist([entorno])])
        if contains(declaracion.actions, "kms:TagResource") && declaracion.resources == toset(["*"])
      ]
    ]))
    error_message = "Etiquetar sin recurso solo debe valer para llaves sin etiqueta de entorno o ya del entorno, así una llave de otro entorno no puede pasar a este."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_proteccion[entorno].statement :
        !anytrue([for condicion in declaracion.condition : condicion.variable == "aws:ResourceTag/Entorno"])
        if contains(declaracion.actions, "kms:CreateKey")
      ]
    ]))
    error_message = "Crear una llave no debe exigir nada sobre la etiqueta del recurso: KMS la evalúa con las mismas etiquetas que se le ponen al crearla, y con la condición Null el pipeline no puede crear ninguna."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_proteccion[entorno].statement : [
          for recurso in declaracion.resources : recurso == "*" || strcontains(recurso, ":us-east-1:123456789012:")
        ]
      ]
    ]))
    error_message = "La escritura del WAF solo debe tocar us-east-1 de esta cuenta."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_proteccion) == 3
    error_message = "Cada despliegue debe tener la escritura del WAF de su propio entorno."
  }
}

run "la_zona_de_puriy_es_publica_y_cuelga_del_dominio" {
  command = plan

  assert {
    condition     = aws_route53_zone.this.name == "puriy.andr2116d.online"
    error_message = "La zona debe ser puriy.andr2116d.online, el subdominio que GoDaddy delega a Route 53."
  }

  assert {
    condition     = length(aws_route53_zone.this.vpc) == 0
    error_message = "La zona debe ser pública, porque la resuelve cualquiera en internet."
  }

  assert {
    condition     = !aws_route53_zone.this.force_destroy
    error_message = "Borrar la zona no debe llevarse sus registros sin aviso."
  }
}

run "las_consultas_de_la_zona_quedan_registradas_y_cifradas" {
  command = apply

  assert {
    condition     = aws_route53_query_log.this.zone_id == aws_route53_zone.this.zone_id && aws_route53_query_log.this.cloudwatch_log_group_arn == aws_cloudwatch_log_group.consultas_dns.arn
    error_message = "La zona debe mandar sus consultas al grupo de logs de consultas."
  }

  assert {
    condition     = aws_cloudwatch_log_group.consultas_dns.region == "us-east-1" && aws_cloudwatch_log_group.consultas_dns.name == "/aws/route53/puriy.andr2116d.online"
    error_message = "Route 53 solo registra consultas en un grupo de us-east-1, y el nombre debe empezar con /aws/route53/."
  }

  assert {
    condition     = aws_cloudwatch_log_group.consultas_dns.retention_in_days >= 365 && aws_cloudwatch_log_group.consultas_dns.kms_key_id == aws_kms_key.consultas_dns.arn
    error_message = "Las consultas deben guardarse al menos un año y cifradas con su propia llave."
  }

  assert {
    condition     = aws_kms_key.consultas_dns.region == "us-east-1" && aws_kms_key.consultas_dns.enable_key_rotation
    error_message = "La llave de las consultas debe estar en us-east-1, junto a sus logs, y rotar sola."
  }

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.escritura_consultas_dns.statement :
      declaracion.actions == toset(["logs:CreateLogStream", "logs:PutLogEvents"]) &&
      declaracion.resources == toset(["arn:aws:logs:us-east-1:123456789012:log-group:/aws/route53/puriy.andr2116d.online:*"]) &&
      anytrue([for principal in declaracion.principals : principal.identifiers == toset(["route53.amazonaws.com"])]) &&
      anytrue([for condicion in declaracion.condition : condicion.variable == "aws:SourceAccount" && condicion.values == tolist(["123456789012"])])
    ])
    error_message = "Solo Route 53 de esta cuenta debe poder escribir, y solo en el grupo de logs de esta zona."
  }
}

run "la_zona_entrega_lo_que_necesitan_godaddy_y_los_entornos" {
  command = apply

  assert {
    condition     = output.zona_name_servers == aws_route53_zone.this.name_servers
    error_message = "La salida debe dar los servidores de nombres de la zona, que se copian como registros NS en GoDaddy."
  }

  assert {
    condition     = output.zona_id == aws_route53_zone.this.zone_id
    error_message = "La salida debe dar el ID de la zona, donde los entornos crean sus registros."
  }
}

run "la_imagen_de_la_api_se_guarda_una_vez_para_los_tres_entornos" {
  command = apply

  assert {
    condition     = aws_ecr_repository.api.name == "puriy-project-api" && aws_ecr_repository.api.image_tag_mutability == "IMMUTABLE"
    error_message = "Debe haber un solo repositorio para los tres entornos, con etiquetas que no se pueden pisar: la imagen que pasó por dev es la misma que llega a prod."
  }

  assert {
    condition     = one(aws_ecr_repository.api.image_scanning_configuration).scan_on_push
    error_message = "Cada imagen debe escanearse al subirla."
  }

  assert {
    condition     = one(aws_ecr_repository.api.encryption_configuration).encryption_type == "KMS" && one(aws_ecr_repository.api.encryption_configuration).kms_key == aws_kms_key.imagenes.arn
    error_message = "Las imágenes deben cifrarse con su propia llave."
  }

  assert {
    condition     = aws_kms_key.imagenes.enable_key_rotation && !aws_ecr_repository.api.force_delete
    error_message = "La llave debe rotar sola y borrar el repositorio no debe llevarse las imágenes sin aviso."
  }

  assert {
    condition = anytrue([
      for regla in jsondecode(aws_ecr_lifecycle_policy.api.policy).rules :
      regla.selection.tagStatus == "untagged" && regla.action.type == "expire"
    ])
    error_message = "Las capas sin etiqueta deben borrarse solas para no pagar por ellas."
  }

  assert {
    condition     = output.repositorio_api_url == aws_ecr_repository.api.repository_url
    error_message = "La salida debe dar la dirección del repositorio, que usa el pipeline para subir la imagen."
  }
}

run "el_plan_solo_lee_la_api" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_api.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^[a-z0-9-]+:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura de la API solo debe tener acciones Describe, Get o List, sin comodines."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_api.statement : [
        for accion in declaracion.actions :
        startswith(accion, "elasticloadbalancing:Describe") || contains(["ecs:DescribeTaskDefinition", "route53:ListHostedZones", "route53:ListHostedZonesByName", "ec2:DescribeManagedPrefixLists"], accion)
      ] if declaracion.resources == toset(["*"])
    ]))
    error_message = "Solo las acciones que AWS no deja limitar por recurso pueden ir sobre *."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.lectura_api.statement :
      contains(declaracion.actions, "ecr:ListTagsForResource") && contains(declaracion.actions, "ecr:DescribeRepositories")
    ])
    error_message = "Leer el repositorio incluye leer sus etiquetas: Terraform las pide al buscarlo y, sin ese permiso, el plan falla."
  }

  assert {
    condition = alltrue([
      for accion in ["ecs:ListServiceDeployments", "ecs:DescribeServiceDeployments", "ecs:DescribeServiceRevisions"] :
      anytrue([for declaracion in data.aws_iam_policy_document.lectura_api.statement : contains(declaracion.actions, accion)])
    ])
    error_message = "El despliegue debe poder leer los despliegues del servicio: Terraform los consulta mientras espera que las tareas nuevas estén sanas."
  }

}

run "cada_despliegue_solo_toca_la_api_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_api[entorno].statement : [
          for accion in declaracion.actions : !strcontains(accion, "*")
        ]
      ]
    ]))
    error_message = "La escritura de la API no debe usar comodines en las acciones."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_api[entorno].statement : [
          for recurso in declaracion.resources : strcontains(recurso, "puriy-project-${entorno}")
        ] if startswith(declaracion.sid, "Ecs") || startswith(declaracion.sid, "Balanceador")
      ]
    ]))
    error_message = "El clúster, el servicio, las tareas y el balanceador solo deben tocarse con el nombre del propio entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_api[entorno].statement :
        anytrue([for condicion in declaracion.condition : condicion.variable == "elasticloadbalancing:Scheme" && condicion.values == tolist(["internal"])])
        if contains(declaracion.actions, "elasticloadbalancing:CreateLoadBalancer")
      ])
    ])
    error_message = "El pipeline solo debe poder crear balanceadores internos, así ninguno queda expuesto a internet."
  }

  assert {
    condition = alltrue([
      for entorno, nombres in { dev = ["dev.puriy.andr2116d.online", "*.dev.puriy.andr2116d.online"], qa = ["qa.puriy.andr2116d.online", "*.qa.puriy.andr2116d.online"], prod = ["puriy.andr2116d.online", "*.puriy.andr2116d.online"] } : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_api[entorno].statement :
        anytrue([for condicion in declaracion.condition : contains(["acm:DomainNames", "route53:ChangeResourceRecordSetsNormalizedRecordNames"], condicion.variable) && condicion.test == "ForAllValues:StringLike" && condicion.values == tolist(nombres)])
        if contains(declaracion.actions, "acm:RequestCertificate") || contains(declaracion.actions, "route53:ChangeResourceRecordSets")
      ])
    ])
    error_message = "Cada entorno solo debe pedir certificados y cambiar registros con los nombres de su propio dominio."
  }

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.escritura_api["prod"].statement :
      anytrue([for condicion in declaracion.condition : condicion.test == "ForAllValues:StringNotLike" && toset(condicion.values) == toset(["dev.puriy.andr2116d.online", "*.dev.puriy.andr2116d.online", "qa.puriy.andr2116d.online", "*.qa.puriy.andr2116d.online"])])
      if contains(declaracion.actions, "acm:RequestCertificate") || contains(declaracion.actions, "route53:ChangeResourceRecordSets")
    ])
    error_message = "Prod usa la raíz de la zona, así que debe excluir los nombres de dev y qa para no tocarlos."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_api[entorno].statement :
        anytrue([for condicion in declaracion.condition : condicion.variable == "route53:ChangeResourceRecordSetsRecordTypes" && toset(condicion.values) == toset(["A", "AAAA", "CNAME", "MX", "TXT"])])
        if contains(declaracion.actions, "route53:ChangeResourceRecordSets")
      ])
    ])
    error_message = "Los entornos solo deben crear registros A, AAAA, CNAME y los MX y TXT del correo; nunca NS, que delegaría parte de la zona."
  }

  assert {
    condition = (
      anytrue([for declaracion in data.aws_iam_policy_document.escritura_api["dev"].statement : contains(declaracion.actions, "ecr:PutImage")])
      && alltrue([for entorno in ["qa", "prod"] : alltrue([for declaracion in data.aws_iam_policy_document.escritura_api[entorno].statement : !contains(declaracion.actions, "ecr:PutImage")])])
    )
    error_message = "Solo dev debe subir imágenes: qa y prod despliegan la misma que ya pasó por dev."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_api) == 3
    error_message = "Cada despliegue debe tener la escritura de la API de su propio entorno."
  }
}

run "el_pipeline_lee_las_etiquetas_de_todo_lo_que_lee" {
  command = apply

  # Terraform lee las etiquetas de cada recurso al refrescarlo; EC2 e IAM las devuelven junto con el
  # recurso, los demás servicios las piden con una acción aparte.
  variables {
    etiquetas_por_servicio = {
      "acm"                     = "acm:ListTagsForCertificate"
      "application-autoscaling" = "application-autoscaling:ListTagsForResource"
      "appsync"                 = "appsync:ListTagsForResource"
      "cloudwatch"              = "cloudwatch:ListTagsForResource"
      "cognito-idp"             = "cognito-idp:ListTagsForResource"
      "ecr"                     = "ecr:ListTagsForResource"
      "ecs"                     = "ecs:ListTagsForResource"
      "elasticache"             = "elasticache:ListTagsForResource"
      "elasticloadbalancing"    = "elasticloadbalancing:DescribeTags"
      "kms"                     = "kms:ListResourceTags"
      "lambda"                  = "lambda:ListTags"
      "logs"                    = "logs:ListTagsForResource"
      "rds"                     = "rds:ListTagsForResource"
      "route53"                 = "route53:ListTagsForResource"
      "route53resolver"         = "route53resolver:ListTagsForResource"
      "s3"                      = "s3:GetBucketTagging"
      "scheduler"               = "scheduler:ListTagsForResource"
      "secretsmanager"          = "secretsmanager:DescribeSecret"
      "sns"                     = "sns:ListTagsForResource"
      "sqs"                     = "sqs:ListQueueTags"
      "wafv2"                   = "wafv2:ListTagsForResource"
      "xray"                    = "xray:ListTagsForResource"
    }
  }

  assert {
    condition = alltrue([
      for servicio, accion in var.etiquetas_por_servicio :
      contains(flatten([
        for politica in [data.aws_iam_policy_document.lectura_red, data.aws_iam_policy_document.lectura_base_datos, data.aws_iam_policy_document.lectura_identidad, data.aws_iam_policy_document.lectura_proteccion, data.aws_iam_policy_document.lectura_api, data.aws_iam_policy_document.lectura_frontend, data.aws_iam_policy_document.lectura_funciones, data.aws_iam_policy_document.lectura_mensajeria, data.aws_iam_policy_document.lectura_almacenamiento, data.aws_iam_policy_document.lectura_cache, data.aws_iam_policy_document.lectura_tiempo_real, data.aws_iam_policy_document.lectura_operacion] :
        [for declaracion in politica.statement : declaracion.actions]
      ]), accion)
      if anytrue(flatten([
        for politica in [data.aws_iam_policy_document.lectura_red, data.aws_iam_policy_document.lectura_base_datos, data.aws_iam_policy_document.lectura_identidad, data.aws_iam_policy_document.lectura_proteccion, data.aws_iam_policy_document.lectura_api, data.aws_iam_policy_document.lectura_frontend, data.aws_iam_policy_document.lectura_funciones, data.aws_iam_policy_document.lectura_mensajeria, data.aws_iam_policy_document.lectura_almacenamiento, data.aws_iam_policy_document.lectura_cache, data.aws_iam_policy_document.lectura_tiempo_real, data.aws_iam_policy_document.lectura_operacion] :
        [for declaracion in politica.statement : [for a in declaracion.actions : startswith(a, "${servicio}:")]]
      ]))
    ])
    error_message = "Si el pipeline lee algo de un servicio, también debe poder leer sus etiquetas; si no, el plan falla al refrescarlo."
  }
}

run "el_plan_solo_lee_la_web" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_frontend.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^[a-z0-9-]+:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura de la web solo debe tener acciones Describe, Get o List, sin comodines."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_frontend.statement : [
        for accion in declaracion.actions : contains(["cloudfront:ListCachePolicies", "cloudfront:ListOriginRequestPolicies", "ec2:DescribeInstances", "ec2:DescribeRegions"], accion)
      ] if declaracion.resources == toset(["*"])
    ]))
    error_message = "Solo las acciones que AWS no deja limitar por recurso pueden ir sobre *."
  }

}

run "cada_despliegue_solo_toca_la_web_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_frontend[entorno].statement : [
          for accion in declaracion.actions : !strcontains(accion, "*")
        ]
      ]
    ]))
    error_message = "La escritura de la web no debe usar comodines en las acciones."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_frontend[entorno].statement : [
          for recurso in declaracion.resources : strcontains(recurso, "puriy-project-${entorno}-")
        ] if startswith(declaracion.sid, "S3") || declaracion.sid == "CloudFrontFuncionesDelEntorno"
      ]
    ]))
    error_message = "El bucket, sus archivos y las funciones solo deben tocarse con el nombre del propio entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_frontend[entorno].statement :
        anytrue([for condicion in declaracion.condition : condicion.variable == "aws:RequestTag/Entorno" && condicion.values == tolist([entorno])])
        if declaracion.sid == "CloudFrontCrearConSuEtiqueta"
      ])
    ])
    error_message = "Crear una distribución, un origen privado o una función debe exigir la etiqueta del propio entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_frontend[entorno].statement :
        toset(declaracion.actions) == toset(["kms:Decrypt", "kms:GenerateDataKey"])
        && anytrue([for condicion in declaracion.condition : condicion.variable == "kms:ViaService" && condicion.values == tolist(["s3.sa-east-1.amazonaws.com"])])
        && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:ResourceTag/Entorno" && condicion.values == tolist([entorno])])
      ])
    ])
    error_message = "Subir la web solo debe usar la llave del propio entorno, y solo a través de S3."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_frontend[entorno].statement :
        anytrue([for condicion in declaracion.condition : condicion.variable == "aws:ResourceTag/Entorno" && condicion.values == tolist([entorno])])
        if contains(declaracion.actions, "acm:DeleteCertificate")
      ])
    ])
    error_message = "Borrar un certificado de la web solo debe valer para los del propio entorno."
  }

  # El provider pone las etiquetas por defecto también en config.json, y al borrar el entorno
  # elimina cada versión guardada del archivo.
  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_frontend[entorno].statement :
        length(setsubtract(["s3:PutObject", "s3:PutObjectTagging", "s3:DeleteObject", "s3:DeleteObjectVersion"], declaracion.actions)) == 0
      ])
    ])
    error_message = "Terraform debe poder subir config.json con sus etiquetas y borrar todas sus versiones."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_frontend) == 3
    error_message = "Cada despliegue debe tener la escritura de la web de su propio entorno."
  }
}

run "los_artefactos_se_guardan_una_vez_privados_y_cifrados" {
  command = apply

  assert {
    condition     = aws_s3_bucket.artefactos.bucket == "puriy-project-artefactos-123456789012" && aws_s3_bucket_versioning.artefactos.versioning_configuration[0].status == "Enabled"
    error_message = "Debe haber un solo bucket de artefactos para los tres entornos, con versiones."
  }

  assert {
    condition = alltrue([
      aws_s3_bucket_public_access_block.artefactos.block_public_acls,
      aws_s3_bucket_public_access_block.artefactos.block_public_policy,
      aws_s3_bucket_public_access_block.artefactos.ignore_public_acls,
      aws_s3_bucket_public_access_block.artefactos.restrict_public_buckets,
    ])
    error_message = "El bucket de artefactos debe bloquear todo acceso público."
  }

  assert {
    condition     = one(one(aws_s3_bucket_server_side_encryption_configuration.artefactos.rule).apply_server_side_encryption_by_default).kms_master_key_id == aws_kms_key.artefactos.arn
    error_message = "Los artefactos deben cifrarse con su propia llave."
  }

  assert {
    condition     = output.bucket_artefactos_id == aws_s3_bucket.artefactos.id
    error_message = "La salida debe dar el bucket donde el pipeline sube los zip de las Lambdas."
  }
}

run "el_plan_solo_lee_las_funciones" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_funciones.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^[a-z0-9-]+:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura de las funciones solo debe tener acciones Describe, Get o List, sin comodines."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_funciones.statement : [
        for recurso in declaracion.resources : strcontains(recurso, "puriy-project-") && recurso != "*"
      ]
    ]))
    error_message = "La lectura de las funciones solo debe tocar recursos de Puriy."
  }

}

run "cada_despliegue_solo_toca_las_funciones_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_funciones[entorno].statement : [
          for accion in declaracion.actions : !strcontains(accion, "*")
        ]
      ]
    ]))
    error_message = "La escritura de las funciones no debe usar comodines en las acciones."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_funciones[entorno].statement : [
          for recurso in declaracion.resources : strcontains(recurso, "puriy-project-${entorno}-")
        ] if contains(["FuncionesDelEntorno", "ColasDelEntorno", "PasarRolesALasFunciones"], declaracion.sid)
      ]
    ]))
    error_message = "Las funciones, sus colas y sus roles solo deben tocarse con el nombre del propio entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_funciones[entorno].statement :
        declaracion.actions == toset(["iam:PassRole"]) && anytrue([for condicion in declaracion.condition : condicion.variable == "iam:PassedToService" && condicion.values == tolist(["lambda.amazonaws.com"])])
      ])
    ])
    error_message = "Los roles de las funciones solo deben pasarse a Lambda."
  }

  assert {
    condition = (
      anytrue([for declaracion in data.aws_iam_policy_document.escritura_funciones["dev"].statement : contains(declaracion.actions, "s3:PutObject")])
      && alltrue([for entorno in ["qa", "prod"] : alltrue([for declaracion in data.aws_iam_policy_document.escritura_funciones[entorno].statement : !contains(declaracion.actions, "s3:PutObject")])])
    )
    error_message = "Solo dev debe subir los zip de las Lambdas: qa y prod despliegan los mismos que pasaron por dev."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_funciones) == 3
    error_message = "Cada despliegue debe tener la escritura de las funciones de su propio entorno."
  }
}

run "el_plan_solo_lee_la_mensajeria" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_mensajeria.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^[a-z0-9-]+:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura de la mensajería solo debe tener acciones Describe, Get o List, sin comodines."
  }

}

run "cada_despliegue_solo_toca_los_temas_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_mensajeria[entorno].statement : [
          for recurso in declaracion.resources : strcontains(recurso, ":puriy-project-${entorno}-") && !strcontains(join("", declaracion.actions), "*")
        ]
      ]
    ]))
    error_message = "Los temas solo deben tocarse con el nombre del propio entorno, sin comodines en las acciones."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_mensajeria[entorno].statement :
        anytrue([for condicion in declaracion.condition : condicion.test == "StringLike" && condicion.variable == "sns:Endpoint" && condicion.values == tolist(["arn:aws:sqs:sa-east-1:123456789012:puriy-project-${entorno}-*"])])
        && anytrue([for condicion in declaracion.condition : condicion.test == "StringEquals" && condicion.variable == "sns:Protocol" && condicion.values == tolist(["sqs"])])
        if contains(declaracion.actions, "sns:Subscribe")
      ])
    ])
    error_message = "Cada entorno solo debe suscribir a sus temas sus propias colas, y solo como colas de SQS."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_mensajeria) == 3
    error_message = "Cada despliegue debe tener la escritura de la mensajería de su propio entorno."
  }
}

# IAM deja hasta 20 políticas administradas por rol. Si cada capacidad sumara su propia lectura,
# los roles de despliegue llegarían al límite antes de que el equipo agregue las suyas.
run "las_lecturas_van_juntas_en_pocas_politicas_y_las_tiene_cada_rol" {
  command = apply

  # Al juntar varios documentos, dos declaraciones con el mismo Sid hacen fallar el plan.
  assert {
    condition = alltrue([
      for documentos in [
        [data.aws_iam_policy_document.lectura_red, data.aws_iam_policy_document.lectura_base_datos, data.aws_iam_policy_document.lectura_identidad, data.aws_iam_policy_document.lectura_proteccion],
        [data.aws_iam_policy_document.lectura_api, data.aws_iam_policy_document.lectura_frontend, data.aws_iam_policy_document.lectura_funciones, data.aws_iam_policy_document.lectura_mensajeria],
        [data.aws_iam_policy_document.lectura_almacenamiento, data.aws_iam_policy_document.lectura_cache, data.aws_iam_policy_document.lectura_tiempo_real, data.aws_iam_policy_document.lectura_operacion, data.aws_iam_policy_document.lectura_correo],
      ] : length(distinct(flatten([for documento in documentos : [for declaracion in documento.statement : declaracion.sid]]))) == length(flatten([for documento in documentos : [for declaracion in documento.statement : declaracion.sid]]))
    ])
    error_message = "Las declaraciones que van en una misma lectura deben tener Sids distintos."
  }

  assert {
    condition     = length(aws_iam_policy.lectura) <= 3
    error_message = "Las lecturas deben ir juntas en tres políticas como máximo."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue([
        for grupo, politica in aws_iam_policy.lectura :
        aws_iam_role_policy_attachment.despliegue_lectura["${entorno}-${grupo}"].role == aws_iam_role.despliegue[entorno].name
      ])
    ]) && length(aws_iam_role_policy_attachment.despliegue_lectura) == 3 * length(aws_iam_policy.lectura)
    error_message = "Cada rol de despliegue debe tener todas las lecturas."
  }

  assert {
    condition     = alltrue([for adjunto in aws_iam_role_policy_attachment.plan_lectura : adjunto.role == aws_iam_role.plan.name]) && length(aws_iam_role_policy_attachment.plan_lectura) == length(aws_iam_policy.lectura)
    error_message = "El rol del plan debe tener todas las lecturas."
  }
}

run "el_plan_solo_lee_los_buckets_y_los_secretos" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_almacenamiento.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^[a-z0-9-]+:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura de los buckets y los secretos solo debe tener acciones Describe, Get o List, sin comodines."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_almacenamiento.statement : [
        for accion in declaracion.actions : accion != "secretsmanager:GetSecretValue"
      ]
    ]))
    error_message = "El pipeline no debe leer el valor de ningún secreto."
  }
}

run "cada_despliegue_solo_toca_los_buckets_y_los_secretos_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_almacenamiento[entorno].statement : [
          for recurso in declaracion.resources : strcontains(recurso, ":puriy-project-${entorno}-") && !strcontains(join("", declaracion.actions), "*")
        ] if declaracion.sid != "CifrarSecretosDelEntorno"
      ]
    ]))
    error_message = "Los buckets y los secretos solo deben tocarse con el nombre del propio entorno, sin comodines en las acciones."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_almacenamiento[entorno].statement :
        contains(declaracion.actions, "secretsmanager:CreateSecret")
        && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:RequestTag/Entorno" && condicion.values == tolist([entorno])])
      ])
    ])
    error_message = "Un secreto debe nacer con la etiqueta de su entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_almacenamiento[entorno].statement :
        anytrue([for condicion in declaracion.condition : condicion.variable == "kms:ViaService" && condicion.values == tolist(["secretsmanager.sa-east-1.amazonaws.com"])])
        && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:ResourceTag/Entorno" && condicion.values == tolist([entorno])])
        if declaracion.sid == "CifrarSecretosDelEntorno"
      ])
    ])
    error_message = "Cifrar un secreto solo debe usar las llaves del propio entorno, y solo a través de Secrets Manager."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : length(setsubtract([
        "s3:PutBucketCORS",
        "s3:PutBucketNotification",
        "s3:PutBucketObjectLockConfiguration",
      ], flatten([for declaracion in data.aws_iam_policy_document.escritura_almacenamiento[entorno].statement : declaracion.actions]))) == 0
    ])
    error_message = "El equipo necesita CORS para subir fotos, avisos a Lambda y el bloqueo de objetos del libro de reclamaciones."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_almacenamiento) == 3
    error_message = "Cada despliegue debe tener la escritura de sus buckets y secretos."
  }
}

run "el_plan_solo_lee_la_cache" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_cache.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^[a-z0-9-]+:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura de la caché solo debe tener acciones Describe, Get o List, sin comodines."
  }

  assert {
    condition     = aws_iam_service_linked_role.elasticache.aws_service_name == "elasticache.amazonaws.com"
    error_message = "El rol vinculado de ElastiCache se crea una vez en global, así ningún despliegue necesita crear roles vinculados."
  }
}

run "cada_despliegue_solo_toca_la_cache_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_cache[entorno].statement :
        declaracion.actions == toset(["elasticache:CreateReplicationGroup"]) && declaracion.resources == toset(["arn:aws:elasticache:sa-east-1:123456789012:parametergroup:*"])
      ])
    ])
    error_message = "Crear la caché pide permiso sobre cualquier grupo de parámetros, aunque use el de AWS por defecto; solo para crearla."
  }

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_cache[entorno].statement : [
          for recurso in declaracion.resources : strcontains(recurso, ":puriy-project-${entorno}-") || strcontains(recurso, ":parametergroup:default.")
        ] if declaracion.sid == "CacheDelEntorno"
      ]
    ]))
    error_message = "La caché, sus grupos y sus usuarios solo deben tocarse con el nombre del propio entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_cache[entorno].statement :
        anytrue([for condicion in declaracion.condition : condicion.variable == "kms:ViaService" && toset(condicion.values) == toset(["dax.sa-east-1.amazonaws.com", "elasticache.sa-east-1.amazonaws.com"])])
        && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:ResourceTag/Entorno" && condicion.values == tolist([entorno])])
        if declaracion.sid == "CifrarLaCacheDelEntorno"
      ])
    ])
    error_message = "La caché solo debe cifrarse con llaves del propio entorno, y solo a través de ElastiCache, que crea su grant por el servicio de DAX."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_cache) == 3
    error_message = "Cada despliegue debe tener la escritura de la caché de su entorno."
  }
}

run "el_plan_solo_lee_el_tiempo_real" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_tiempo_real.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^[a-z0-9-]+:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura del tiempo real solo debe tener acciones Describe, Get o List, sin comodines."
  }
}

run "cada_despliegue_solo_toca_el_tiempo_real_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_tiempo_real[entorno].statement :
        anytrue([for condicion in declaracion.condition : contains(["aws:RequestTag/Entorno", "aws:ResourceTag/Entorno"], condicion.variable) && condicion.values == tolist([entorno])])
        if declaracion.sid != "PasarRolesAlTiempoReal"
      ])
    ])
    error_message = "Las API de AppSync llevan un ID que inventa AWS, así que cada acción debe exigir la etiqueta del propio entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_tiempo_real[entorno].statement :
        declaracion.actions == toset(["iam:PassRole"]) && anytrue([for condicion in declaracion.condition : condicion.variable == "iam:PassedToService" && condicion.values == tolist(["appsync.amazonaws.com"])])
      ])
    ])
    error_message = "Los roles del tiempo real solo deben pasarse a AppSync."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_tiempo_real) == 3
    error_message = "Cada despliegue debe tener la escritura del tiempo real de su entorno."
  }
}

run "el_plan_solo_lee_la_operacion" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_operacion.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^[a-z0-9-]+:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura de la operación solo debe tener acciones Describe, Get o List, sin comodines."
  }
}

run "cada_despliegue_solo_toca_la_operacion_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for entorno in ["dev", "qa", "prod"] : [
        for declaracion in data.aws_iam_policy_document.escritura_operacion[entorno].statement : [
          for recurso in declaracion.resources : strcontains(recurso, "puriy-project-${entorno}-")
        ] if contains(["AlarmasDelEntorno", "TablerosDelEntorno", "TrazasDelEntorno", "HorariosDelEntorno", "PasarRolesALosHorarios"], declaracion.sid)
      ]
    ]))
    error_message = "Las alarmas, los tableros, las trazas y los horarios solo deben tocarse con el nombre del propio entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_operacion[entorno].statement :
        anytrue([for condicion in declaracion.condition : condicion.variable == "application-autoscaling:service-namespace" && condicion.values == tolist(["ecs"])])
        if anytrue([for accion in declaracion.actions : startswith(accion, "application-autoscaling:") && accion != "application-autoscaling:TagResource"])
      ])
    ])
    error_message = "El autoescalado solo debe valer para servicios de ECS."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_operacion[entorno].statement :
        anytrue([for condicion in declaracion.condition : condicion.variable == "aws:RequestTag/Entorno" && condicion.values == tolist([entorno])])
        if contains(declaracion.actions, "application-autoscaling:TagResource")
      ])
    ])
    error_message = "Un objetivo de autoescalado solo debe etiquetarse con el propio entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_operacion[entorno].statement :
        declaracion.actions == toset(["iam:PassRole"]) && anytrue([for condicion in declaracion.condition : condicion.variable == "iam:PassedToService" && condicion.values == tolist(["scheduler.amazonaws.com"])])
      ])
    ])
    error_message = "Los roles de los horarios solo deben pasarse a EventBridge Scheduler."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_operacion) == 3
    error_message = "Cada despliegue debe tener la escritura de la operación de su entorno."
  }
}

# Lo que una historia del equipo necesita y no estaba, encontrado al simular sus acciones con el rol
# de despliegue de dev.
run "la_busqueda_puede_guardar_respuestas_en_cloudfront" {
  command = apply

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : length(setsubtract([
        "cloudfront:CreateCachePolicy",
        "cloudfront:CreateOriginRequestPolicy",
        "cloudfront:DeleteCachePolicy",
        "cloudfront:DeleteOriginRequestPolicy",
        "cloudfront:UpdateCachePolicy",
        "cloudfront:UpdateOriginRequestPolicy",
      ], flatten([for declaracion in data.aws_iam_policy_document.escritura_frontend[entorno].statement : declaracion.actions]))) == 0
    ])
    error_message = "La búsqueda guarda la lista de ciudades en CloudFront con su propia política de caché."
  }
}

run "el_autoescalado_puede_crear_sus_alarmas" {
  command = apply

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_operacion[entorno].statement :
        declaracion.resources == toset(["arn:aws:cloudwatch:sa-east-1:123456789012:alarm:TargetTracking-service/puriy-project-${entorno}/*"])
        if declaracion.sid == "AlarmasDelAutoescalado"
      ])
    ])
    error_message = "El autoescalado nombra sus alarmas con el clúster, que se llama puriy-project-<entorno> sin guion final."
  }
}

run "las_alarmas_de_errores_pueden_medir_los_logs" {
  command = apply

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_red_servicios[entorno].statement :
        length(setsubtract(["logs:DeleteMetricFilter", "logs:PutMetricFilter"], declaracion.actions)) == 0
        && declaracion.resources == toset(["arn:aws:logs:sa-east-1:123456789012:log-group:/puriy-project/${entorno}/*"])
      ])
    ]) && contains(flatten([for declaracion in data.aws_iam_policy_document.lectura_red.statement : declaracion.actions]), "logs:DescribeMetricFilters")
    error_message = "Las alarmas de errores cuentan líneas de los logs del entorno con filtros de métricas."
  }
}

# Los planes de respaldo llevan un ID que inventa AWS y no aceptan condiciones por etiqueta: si los
# creara el pipeline, dev podría borrar los de prod. Por eso viven aquí.
run "prod_guarda_sus_respaldos_en_dos_regiones_y_dev_prueba_lo_mismo" {
  command = apply

  assert {
    condition     = toset(keys(module.respaldo)) == toset(["dev", "prod"])
    error_message = "Solo dev, para probar el respaldo, y prod tienen plan; qa se rehace cuando hace falta."
  }

  assert {
    condition = (
      one(one([for regla in module.respaldo["prod"].plan_reglas : regla if regla.rule_name == "diaria"]).lifecycle).delete_after == 35
      && one(one([for regla in module.respaldo["prod"].plan_reglas : regla if regla.rule_name == "semanal"]).lifecycle).delete_after == 185
      && module.respaldo["prod"].boveda_copia_arn != null
    )
    error_message = "Prod debe guardar las copias diarias 35 días y las semanales 185, también en us-east-1."
  }

  assert {
    condition     = module.respaldo["dev"].boveda_copia_arn != null && length(module.respaldo["dev"].plan_reglas) == 1
    error_message = "Dev prueba lo mismo que prod, con la copia a us-east-1, pero solo con copias diarias."
  }
}

run "cada_despliegue_solo_conecta_colas_con_sus_propias_funciones" {
  command = apply

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_funciones[entorno].statement :
        contains(declaracion.actions, "lambda:CreateEventSourceMapping") && anytrue([
          for condicion in declaracion.condition :
          condicion.variable == "lambda:FunctionArn" && condicion.values == tolist(["arn:aws:lambda:sa-east-1:123456789012:function:puriy-project-${entorno}-*"])
        ])
      ])
    ])
    error_message = "Cada despliegue solo debe conectar una cola con funciones de su propio entorno."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.lectura_conexiones.statement : contains(declaracion.actions, "lambda:GetEventSourceMapping")
    ])
    error_message = "El plan debe poder leer las conexiones entre colas y funciones."
  }
}

run "el_plan_puede_inventar_las_contrasenas" {
  command = apply

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.lectura_cache.statement : contains(declaracion.actions, "secretsmanager:GetRandomPassword")
    ])
    error_message = "El plan debe poder pedir las contraseñas que Terraform inventa para sus secretos."
  }
}

run "el_proxy_de_la_base_se_crea_y_cambia_solo_con_la_etiqueta_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] :
      anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_base_datos[entorno].statement :
        contains(declaracion.actions, "rds:ModifyDBProxyTargetGroup") && contains(declaracion.resources, "arn:aws:rds:sa-east-1:123456789012:db-proxy:*") &&
        anytrue([for condicion in declaracion.condition : condicion.variable == "aws:ResourceTag/Entorno" && condicion.values == tolist([entorno])])
      ])
    ])
    error_message = "Cambiar el grupo de destinos también se autoriza sobre el proxy, que solo se toca con la etiqueta de su entorno."
  }

  assert {
    condition = length(setintersection(
      toset(flatten([for declaracion in data.aws_iam_policy_document.lectura_base_datos.statement : declaracion.actions])),
      toset(["rds:DescribeDBProxies", "rds:DescribeDBProxyTargetGroups", "rds:DescribeDBProxyTargets"]),
    )) == 3
    error_message = "El plan debe poder leer el proxy, sus grupos de destinos y sus destinos."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] :
      anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_base_datos[entorno].statement :
        contains(declaracion.actions, "rds:CreateDBProxy") &&
        anytrue([for condicion in declaracion.condition : condicion.variable == "aws:RequestTag/Entorno" && condicion.values == tolist([entorno])])
      ]) &&
      anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_base_datos[entorno].statement :
        contains(declaracion.actions, "rds:DeleteDBProxy") &&
        anytrue([for condicion in declaracion.condition : condicion.variable == "aws:ResourceTag/Entorno" && condicion.values == tolist([entorno])])
      ])
    ])
    error_message = "AWS nombra el proxy con un ID propio: solo se crea y se cambia con la etiqueta de su entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] :
      anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_base_datos[entorno].statement :
        contains(declaracion.actions, "rds:RegisterDBProxyTargets") && contains(declaracion.resources, "arn:aws:rds:sa-east-1:123456789012:db:puriy-project-${entorno}")
      ])
    ])
    error_message = "El proxy solo debe apuntar a la base de su propio entorno."
  }
}

run "el_plan_solo_lee_las_apis_y_el_waf_regional" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_apis.statement : [
        for accion in declaracion.actions :
        accion == "apigateway:GET" || length(regexall("^wafv2:(Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura de las APIs solo debe pedir GET a API Gateway y leer el WAF."
  }
}

run "cada_despliegue_solo_toca_las_apis_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_apis[entorno].statement :
        declaracion.actions == toset(["apigateway:POST"])
        && declaracion.resources == toset(["arn:aws:apigateway:sa-east-1::/restapis"])
        && anytrue([for c in declaracion.condition : c.variable == "aws:RequestTag/Entorno" && c.values == tolist([entorno])])
      ])
    ])
    error_message = "Una API nueva solo se crea con la etiqueta de su entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_apis[entorno].statement :
        anytrue([for c in declaracion.condition : c.variable == "aws:ResourceTag/Entorno" && c.values == tolist([entorno])])
        if anytrue([for recurso in declaracion.resources : strcontains(recurso, "/restapis/")]) && !contains(["PonerElWafEnLosStages", "SoltarElWafAlDestruirElEntorno"], declaracion.sid)
      ])
    ])
    error_message = "Una API y sus partes solo se cambian con la etiqueta de su entorno, que heredan de la API, salvo poner y soltar el WAF, que API Gateway no revisa por etiqueta."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_apis[entorno].statement :
        declaracion.actions == toset(["apigateway:SetWebACL"]) && length(declaracion.condition) == 0
      ])
    ])
    error_message = "API Gateway no revisa la etiqueta del stage al poner el WAF, así que esa sentencia no puede llevar la condición."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_apis[entorno].statement :
        declaracion.actions == toset(["wafv2:DisassociateWebACL"])
      ])
    ]) && !anytrue([for declaracion in data.aws_iam_policy_document.escritura_apis["prod"].statement : declaracion.sid == "SoltarElWafAlDestruirElEntorno"])
    error_message = "Solo dev y qa, que se destruyen, deben poder soltar el WAF de un stage."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_apis[entorno].statement :
        declaracion.actions == toset(["iam:PassRole"])
        && anytrue([for c in declaracion.condition : c.variable == "iam:PassedToService" && c.values == tolist(["apigateway.amazonaws.com"])])
      ])
    ])
    error_message = "El despliegue solo debe pasarle a API Gateway los roles del entorno."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : alltrue(flatten([
        for declaracion in data.aws_iam_policy_document.escritura_apis[entorno].statement : [
          for recurso in declaracion.resources : strcontains(recurso, "regional/webacl/puriy-project-${entorno}-") || strcontains(recurso, "regional/managedruleset/")
        ] if anytrue([for recurso in declaracion.resources : strcontains(recurso, ":wafv2:")])
      ]))
    ])
    error_message = "El WAF regional solo se toca con el nombre del propio entorno."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_apis) == 3
    error_message = "Cada rol de despliegue debe recibir la escritura de las APIs de su entorno."
  }
}

run "api_gateway_escribe_sus_logs_con_un_rol_propio" {
  command = apply

  assert {
    condition     = aws_api_gateway_account.this.cloudwatch_role_arn == aws_iam_role.api_gateway_logs.arn
    error_message = "La cuenta debe darle a API Gateway su rol para escribir logs, o los logs de acceso no se crean."
  }

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.api_gateway_logs.statement : [
        for accion in declaracion.actions : startswith(accion, "logs:") && !strcontains(accion, "*")
      ]
    ]))
    error_message = "El rol de logs de API Gateway solo debe tener acciones de logs, sin comodines."
  }
}

run "dev_y_qa_pueden_vaciar_sus_buckets_al_destruirse" {
  command = apply

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_almacenamiento[entorno].statement :
        contains(declaracion.actions, "s3:DeleteObjectVersion") && declaracion.resources == toset(["arn:aws:s3:::puriy-project-${entorno}-*/*"])
      ])
    ])
    error_message = "Dev y qa se destruyen y vuelven a crear: su despliegue debe poder vaciar sus buckets con versiones."
  }

  assert {
    condition = !anytrue([
      for declaracion in data.aws_iam_policy_document.escritura_almacenamiento["prod"].statement :
      contains(declaracion.actions, "s3:DeleteObjectVersion")
    ])
    error_message = "Prod guarda los comprobantes: su despliegue no debe poder vaciar sus buckets."
  }
}

run "dev_y_qa_pueden_soltar_la_ip_del_nat_al_destruirse" {
  command = apply

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_red[entorno].statement :
        declaracion.sid == "Ec2SoltarIpsAlDestruirElEntorno" && declaracion.actions == toset(["ec2:DisassociateAddress"])
      ])
    ])
    error_message = "Dev y qa deben poder soltar la IP fija del NAT al destruirse, porque EC2 lo revisa sin recurso."
  }

  assert {
    condition = !anytrue([
      for declaracion in data.aws_iam_policy_document.escritura_red["prod"].statement :
      declaracion.sid == "Ec2SoltarIpsAlDestruirElEntorno"
    ])
    error_message = "Prod no se destruye: su despliegue no debe poder soltar IP sin recurso, porque podría soltar la de otro entorno."
  }
}

run "se_puede_esperar_que_se_borre_la_conexion_de_una_lambda" {
  command = apply

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.lectura_conexiones.statement :
      declaracion.actions == toset(["lambda:GetEventSourceMapping"]) && declaracion.resources == toset(["*"])
    ])
    error_message = "Mientras espera que se borre la conexión de una Lambda con su cola, AWS revisa la lectura sobre *."
  }
}

run "dev_y_qa_pueden_borrar_las_interfaces_que_lambda_deja_en_sus_subredes" {
  command = apply

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_red[entorno].statement :
        declaracion.actions == toset(["ec2:DeleteNetworkInterface"]) && declaracion.resources == toset(["arn:aws:ec2:sa-east-1:123456789012:network-interface/*"])
      ])
    ])
    error_message = "Dev y qa deben poder borrar las interfaces que Lambda dejó en sus subredes, o la subred no se borra."
  }

  assert {
    condition = !anytrue([
      for declaracion in data.aws_iam_policy_document.escritura_red["prod"].statement :
      contains(declaracion.actions, "ec2:DeleteNetworkInterface")
    ])
    error_message = "Prod no se destruye: su despliegue no debe borrar interfaces sin etiqueta."
  }
}

run "el_plan_solo_lee_el_correo" {
  command = apply

  assert {
    condition = alltrue(flatten([
      for declaracion in data.aws_iam_policy_document.lectura_correo.statement : [
        for accion in declaracion.actions :
        !strcontains(accion, "*") && length(regexall("^[a-z0-9-]+:(Describe|Get|List)", accion)) > 0
      ]
    ]))
    error_message = "La lectura del correo solo debe tener acciones Describe, Get o List, sin comodines."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.lectura_correo.statement :
      contains(declaracion.actions, "ses:GetConfigurationSetEventDestinations") && contains(declaracion.resources, "arn:aws:ses:sa-east-1:123456789012:configuration-set/puriy-project-*")
    ])
    error_message = "El plan debe poder leer los configuration sets y sus avisos de rebotes."
  }
}

run "cada_despliegue_solo_toca_el_correo_de_su_entorno" {
  command = apply

  assert {
    condition = alltrue([
      for entorno, dominio in { dev = "dev.puriy.andr2116d.online", qa = "qa.puriy.andr2116d.online", prod = "puriy.andr2116d.online" } : alltrue([
        for declaracion in data.aws_iam_policy_document.escritura_correo[entorno].statement :
        declaracion.resources == toset(["arn:aws:ses:sa-east-1:123456789012:identity/${dominio}"]) || declaracion.resources == toset(["arn:aws:ses:sa-east-1:123456789012:configuration-set/puriy-project-${entorno}-correo"])
        if anytrue([for accion in declaracion.actions : startswith(accion, "ses:")])
      ])
    ])
    error_message = "Cada despliegue solo debe tocar la identidad de SES de su propio dominio y su propio configuration set."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_correo[entorno].statement :
        declaracion.resources == toset(["arn:aws:ses:sa-east-1:123456789012:configuration-set/puriy-project-${entorno}-correo"]) && contains(declaracion.actions, "ses:CreateConfigurationSetEventDestination")
      ])
    ])
    error_message = "Cada despliegue debe poder crear su configuration set y el aviso de rebotes."
  }

  assert {
    condition = alltrue([
      for entorno in ["dev", "qa", "prod"] : anytrue([
        for declaracion in data.aws_iam_policy_document.escritura_correo[entorno].statement :
        declaracion.actions == toset(["iam:CreateServiceLinkedRole"]) && anytrue([for condicion in declaracion.condition : condicion.variable == "iam:AWSServiceName" && condicion.values == tolist(["email.cognito-idp.amazonaws.com"])])
      ])
    ])
    error_message = "El único rol que se puede crear es el que Cognito usa para mandar correos con SES."
  }

  assert {
    condition     = length(aws_iam_role_policy_attachment.despliegue_escritura_correo) == 3
    error_message = "Cada despliegue debe tener la escritura del correo de su entorno."
  }
}

run "facturacion_separa_el_costo_por_proyecto_y_por_entorno" {
  command = plan

  assert {
    condition     = toset(keys(aws_ce_cost_allocation_tag.this)) == toset(["Proyecto", "Entorno"])
    error_message = "Facturación debe agrupar el gasto por las etiquetas Proyecto y Entorno que ponen los default_tags de cada entorno."
  }

  assert {
    condition     = alltrue([for etiqueta in aws_ce_cost_allocation_tag.this : etiqueta.status == "Active"])
    error_message = "Una etiqueta de costo inactiva no aparece en Cost Explorer."
  }
}

run "global_dice_por_que_etiquetas_se_separa_el_costo" {
  command = plan

  assert {
    condition     = output.etiquetas_de_costo == tolist(["Entorno", "Proyecto"])
    error_message = "global debe entregar las etiquetas de costo activas."
  }
}
