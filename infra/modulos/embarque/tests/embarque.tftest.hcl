# Con el provider simulado, apply no crea nada en AWS: solo inventa los ID para poder compararlos.
mock_provider "aws" {
  # El simulador inventa texto al azar como JSON de las políticas; el provider exige un JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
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