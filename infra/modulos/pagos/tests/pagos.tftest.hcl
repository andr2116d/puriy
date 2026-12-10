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

  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_secretsmanager_secret" {
    defaults = {
      arn = "arn:aws:secretsmanager:sa-east-1:123456789012:secret:puriy-project-dev-culqi-AbCdEf"
    }
  }

  mock_ephemeral "aws_secretsmanager_random_password" {
    defaults = {
      random_password = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
    }
  }
}

variables {
  proyecto = "puriy-project"
  entorno  = "dev"
}

run "la_llave_de_la_pasarela_se_cifra_con_una_llave_propia_que_rota" {
  command = apply

  assert {
    condition     = aws_secretsmanager_secret.this.name == "puriy-project-dev-culqi"
    error_message = "El secreto debe llevar el nombre del entorno, que es lo único que su rol puede tocar."
  }

  assert {
    condition     = aws_secretsmanager_secret.this.kms_key_id == aws_kms_key.this.arn && aws_kms_key.this.enable_key_rotation
    error_message = "El secreto debe cifrarse con una llave propia que rota."
  }
}
