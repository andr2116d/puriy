# Con el provider simulado, apply no crea nada en AWS: solo inventa los ID para poder compararlos.
mock_provider "aws" {
  # El simulador inventa texto al azar como JSON de las políticas; el provider exige un JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  mock_resource "aws_scheduler_schedule_group" {
    defaults = {
      arn = "arn:aws:scheduler:sa-east-1:123456789012:schedule-group/puriy-project-dev-embarque"
    }
  }

  # El provider revisa que estos atributos sean ARN de verdad.
  mock_data "aws_caller_identity" {
    defaults = {
      account_id = "123456789012"
    }
  }

  mock_resource "aws_sqs_queue" {
    defaults = {
      arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-embarque-errores"
    }
  }

  mock_resource "aws_iam_role" {
    defaults = {
      arn = "arn:aws:iam::123456789012:role/puriy-project-dev-embarque-horarios"
    }
  }
}

variables {
  proyecto    = "puriy-project"
  entorno     = "dev"
  funcion_arn = "arn:aws:lambda:sa-east-1:123456789012:function:puriy-project-dev-generar-manifiesto"
}

run "los_horarios_de_cada_salida_viven_en_un_grupo_del_entorno" {
  command = plan

  assert {
    condition     = aws_scheduler_schedule_group.this.name == "puriy-project-dev-embarque"
    error_message = "El grupo de horarios debe llamarse como el entorno, porque el pipeline solo puede administrar los puriy-project-<entorno>-*."
  }
}

run "el_grupo_de_horarios_sale_del_modulo" {
  command = plan

  assert {
    condition     = output.grupo_horarios_name == "puriy-project-dev-embarque"
    error_message = "El módulo debe entregar el nombre del grupo, porque la API lo necesita para crear el horario de cada salida."
  }
}

run "los_avisos_que_fallan_quedan_en_una_cola_cifrada" {
  command = plan

  assert {
    condition     = aws_sqs_queue.errores.name == "puriy-project-dev-embarque-errores"
    error_message = "La cola debe llamarse como el entorno, porque el pipeline solo puede administrar las colas puriy-project-<entorno>-*."
  }

  assert {
    condition     = aws_sqs_queue.errores.sqs_managed_sse_enabled == true
    error_message = "La cola de errores debe estar cifrada."
  }
}

run "la_cola_de_errores_sale_del_modulo" {
  command = apply

  assert {
    condition     = output.cola_errores_arn == "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-embarque-errores"
    error_message = "El módulo debe entregar la cola, porque la API se la pasa a cada horario como destino de los fallos."
  }
}

run "el_rol_de_los_horarios_invoca_la_funcion_y_registra_los_fallos" {
  command = apply

  assert {
    condition     = aws_iam_role.horarios.name == "puriy-project-dev-embarque-horarios"
    error_message = "El rol debe llamarse como el entorno, porque el pipeline solo puede crear y pasar los roles puriy-project-<entorno>-*."
  }

  assert {
    condition     = contains(flatten([for s in data.aws_iam_policy_document.permisos.statement : tolist(s.resources)]), var.funcion_arn)
    error_message = "El rol debe poder invocar la función generar-manifiesto."
  }

  assert {
    condition     = contains(flatten([for s in data.aws_iam_policy_document.permisos.statement : tolist(s.resources)]), aws_sqs_queue.errores.arn)
    error_message = "El rol debe poder dejar los fallos en la cola de errores."
  }

  assert {
    condition     = alltrue([for s in data.aws_iam_policy_document.permisos.statement : !contains(tolist(s.resources), "*")])
    error_message = "Ningún permiso del rol debe aplicar a todos los recursos."
  }

  assert {
    condition     = output.rol_horarios_arn == "arn:aws:iam::123456789012:role/puriy-project-dev-embarque-horarios"
    error_message = "El módulo debe entregar el rol, porque la API se lo pasa a cada horario que crea."
  }
}

run "un_entorno_desconocido_se_rechaza" {
  command = plan

  variables {
    entorno = "staging"
  }

  expect_failures = [var.entorno]
}

run "una_funcion_que_no_es_lambda_se_rechaza" {
  command = plan

  variables {
    funcion_arn = "arn:aws:sqs:sa-east-1:123456789012:una-cola"
  }

  expect_failures = [var.funcion_arn]
}

run "solo_los_horarios_del_grupo_del_entorno_asumen_el_rol" {
  command = apply

  assert {
    condition     = alltrue([for s in data.aws_iam_policy_document.confianza.statement : alltrue([for p in s.principals : p.type == "Service" && length(p.identifiers) == 1 && contains(p.identifiers, "scheduler.amazonaws.com")])])
    error_message = "Solo EventBridge Scheduler debe poder asumir el rol."
  }

  assert {
    condition     = alltrue([for s in data.aws_iam_policy_document.confianza.statement : anytrue([for c in s.condition : c.variable == "aws:SourceAccount" && c.values == tolist(["123456789012"])])])
    error_message = "El rol solo debe poder asumirse en nombre de esta cuenta."
  }

  assert {
    condition     = alltrue([for s in data.aws_iam_policy_document.confianza.statement : anytrue([for c in s.condition : c.variable == "aws:SourceArn" && c.values == tolist([aws_scheduler_schedule_group.this.arn])])])
    error_message = "El rol solo debe poder asumirse para los horarios del grupo de embarque del entorno, no para cualquier horario de la cuenta."
  }
}
