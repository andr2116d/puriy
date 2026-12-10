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

  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_sns_topic" {
    defaults = {
      arn = "arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-alarmas"
    }
  }
}

variables {
  proyecto = "puriy-project"
  entorno  = "dev"
}

run "el_tema_de_alarmas_es_normal_y_cifrado" {
  command = apply

  assert {
    condition     = aws_sns_topic.this.name == "puriy-project-dev-alarmas" && !aws_sns_topic.this.fifo_topic
    error_message = "El tema de alarmas debe ser normal y no FIFO: CloudWatch no puede avisar a un tema FIFO."
  }

  assert {
    condition     = aws_sns_topic.this.kms_master_key_id == aws_kms_key.this.arn && aws_kms_key.this.enable_key_rotation
    error_message = "El tema debe guardar los avisos cifrados con su propia llave, que rota sola."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.llave.statement :
      declaracion.actions == toset(["kms:Decrypt", "kms:GenerateDataKey*"])
      && anytrue([for principal in declaracion.principals : principal.identifiers == toset(["cloudwatch.amazonaws.com"])])
    ])
    error_message = "CloudWatch debe poder usar la llave, o sus alarmas no llegan al tema cifrado."
  }

  assert {
    condition     = output.tema_alarmas_arn == aws_sns_topic.this.arn && output.llave_arn == aws_kms_key.this.arn
    error_message = "Las salidas deben dar el tema, para suscribirse a los avisos, y su llave."
  }
}

run "rechaza_un_entorno_desconocido" {
  command = plan

  variables {
    entorno = "pruebas"
  }

  expect_failures = [var.entorno]
}