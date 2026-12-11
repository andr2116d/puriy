mock_provider "aws" {
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }
}

variables {
  proyecto = "puriy-project"
  entorno  = "dev"
  llave_huella = {
    alias = "alias/puriy-project-dev-datos-personales-huella"
    arn   = "arn:aws:kms:sa-east-1:123456789012:key/22222222-2222-2222-2222-222222222222"
  }
  red = {
    vpc_id = "vpc-0123456789abcdef0"
  }
  proxy_grupo_seguridad_id = "sg-0aaaaaaaaaaaaaaaa"
}

run "la_lambda_recibe_la_llave_de_huellas" {
  command = apply

  assert {
    condition     = output.variables_entorno == { LLAVE_HUELLA = var.llave_huella.alias }
    error_message = "La Lambda debe recibir la llave con la que calcula las huellas."
  }
}

run "solo_calcula_huellas" {
  command = apply

  assert {
    condition = alltrue([
      for sentencia in data.aws_iam_policy_document.permisos.statement :
      sentencia.actions == toset(["kms:GenerateMac"]) && sentencia.resources == toset([var.llave_huella.arn])
    ])
    error_message = "La Lambda solo debe calcular huellas con su llave: no lee ni cifra datos personales."
  }

  assert {
    condition     = output.permisos_json == data.aws_iam_policy_document.permisos.json
    error_message = "El módulo debe entregar la política completa para la Lambda."
  }
}

run "dentro_de_la_vpc_solo_sale_por_https_y_al_proxy" {
  command = apply

  assert {
    condition     = aws_vpc_security_group_egress_rule.https[0].to_port == 443 && aws_vpc_security_group_egress_rule.https[0].from_port == 443
    error_message = "La Lambda solo debe salir por HTTPS a los servicios de AWS."
  }

  assert {
    condition     = aws_vpc_security_group_egress_rule.proxy[0].referenced_security_group_id == var.proxy_grupo_seguridad_id && aws_vpc_security_group_egress_rule.proxy[0].to_port == 5432
    error_message = "La Lambda debe llegar a PostgreSQL solo en el proxy."
  }

  assert {
    condition     = aws_security_group.this[0].name == "puriy-project-dev-vincular-compras" && output.grupo_seguridad_id == aws_security_group.this[0].id
    error_message = "El grupo de seguridad debe llevar el nombre de la Lambda y salir del módulo para el proxy."
  }
}

run "sin_red_no_hay_grupo_de_seguridad" {
  command = apply

  variables {
    red                      = null
    proxy_grupo_seguridad_id = null
  }

  assert {
    condition     = length(aws_security_group.this) == 0 && output.grupo_seguridad_id == null
    error_message = "Sin red, como en local, no hay grupo de seguridad."
  }
}
