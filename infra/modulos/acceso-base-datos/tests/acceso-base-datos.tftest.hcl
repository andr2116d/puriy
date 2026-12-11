mock_provider "aws" {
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
}

variables {
  proyecto = "puriy-project"
  entorno  = "dev"
  funcion  = "emitir-comprobante"
  base_datos = {
    host               = "puriy-project-dev.proxy-abc.sa-east-1.rds.amazonaws.com"
    resource_id        = "prx-0123456789abcdef0"
    grupo_seguridad_id = "sg-0proxy0000000000"
  }
  red = {
    vpc_id = "vpc-0123456789abcdef0"
  }
}

run "la_lambda_recibe_el_proxy_sin_contrasena" {
  command = apply

  assert {
    condition = alltrue([
      output.variables_entorno["BASE_DATOS_HOST"] == var.base_datos.host,
      output.variables_entorno["BASE_DATOS_NOMBRE"] == "puriy",
      output.variables_entorno["BASE_DATOS_TLS"] == "true",
      output.variables_entorno["BASE_DATOS_USUARIO"] == "puriy_api",
      !contains(keys(output.variables_entorno), "BASE_DATOS_CONTRASENA"),
    ])
    error_message = "En AWS la Lambda debe llegar al proxy con TLS y como puriy_api, sin contraseña de la base."
  }
}

run "solo_entra_a_la_base_como_puriy_api" {
  command = apply

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.permisos.statement :
      sentencia.actions == toset(["rds-db:connect"]) && sentencia.resources == toset(["arn:aws:rds-db:sa-east-1:123456789012:dbuser:prx-0123456789abcdef0/puriy_api"])
    ])
    error_message = "La Lambda solo debe entrar por el proxy y como puriy_api."
  }

  assert {
    condition     = length(data.aws_iam_policy_document.permisos.statement) == 1
    error_message = "El permiso de la base no debe sumar otras acciones."
  }

  assert {
    condition     = output.permisos_json == data.aws_iam_policy_document.permisos.json
    error_message = "El módulo debe entregar la política para sumarla a la de la Lambda."
  }
}

run "dentro_de_la_vpc_solo_sale_por_https_y_al_proxy" {
  command = apply

  assert {
    condition     = aws_vpc_security_group_egress_rule.proxy[0].referenced_security_group_id == var.base_datos.grupo_seguridad_id && aws_vpc_security_group_egress_rule.proxy[0].to_port == 5432
    error_message = "La Lambda debe llegar a PostgreSQL solo en el proxy."
  }

  assert {
    condition     = aws_vpc_security_group_egress_rule.https[0].to_port == 443
    error_message = "La Lambda debe salir por HTTPS a los servicios de AWS."
  }

  assert {
    condition     = aws_security_group.this[0].name == "puriy-project-dev-emitir-comprobante"
    error_message = "El grupo debe llevar el nombre de su Lambda, para reconocerlo en la consola."
  }

  assert {
    condition     = output.grupo_seguridad_id == aws_security_group.this[0].id
    error_message = "El grupo de la Lambda debe salir del módulo, para la red de la Lambda y para que el proxy la deje entrar."
  }
}

run "en_local_no_entra_a_ninguna_vpc" {
  command = apply

  variables {
    entorno = "local"
    red     = null
    base_datos = {
      host        = "postgres"
      resource_id = "local"
      contrasena  = "puriy_api"
    }
  }

  assert {
    condition     = length(aws_security_group.this) == 0 && output.grupo_seguridad_id == null
    error_message = "Sin red no hay grupo de seguridad."
  }

  assert {
    condition     = output.variables_entorno["BASE_DATOS_TLS"] == "false" && output.variables_entorno["BASE_DATOS_CONTRASENA"] == "puriy_api"
    error_message = "En local la Lambda entra a PostgreSQL con contraseña y sin TLS."
  }
}

run "rechaza_un_nombre_de_lambda_con_espacios" {
  command = plan

  variables {
    funcion = "Emitir Comprobante"
  }

  expect_failures = [var.funcion]
}
