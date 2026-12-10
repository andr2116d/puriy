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
}

variables {
  proyecto = "puriy-project"
  entorno  = "dev"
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