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

  mock_resource "aws_s3_bucket" {
    defaults = {
      arn = "arn:aws:s3:::puriy-project-dev-documentos-123456789012"
    }
  }
}

variables {
  proyecto = "puriy-project"
  entorno  = "dev"
}

run "el_bucket_es_privado_y_se_cifra_con_una_llave_propia_que_rota" {
  command = apply

  assert {
    condition     = aws_s3_bucket.this.bucket == "puriy-project-dev-documentos-123456789012"
    error_message = "El bucket debe llevar el entorno y la cuenta en el nombre, que es único en todo AWS."
  }

  assert {
    condition = alltrue([
      aws_s3_bucket_public_access_block.this.block_public_acls, aws_s3_bucket_public_access_block.this.block_public_policy,
      aws_s3_bucket_public_access_block.this.ignore_public_acls, aws_s3_bucket_public_access_block.this.restrict_public_buckets,
    ])
    error_message = "Los comprobantes llevan datos de personas: el bucket no se publica nunca."
  }

  assert {
    condition     = one(aws_s3_bucket_server_side_encryption_configuration.this.rule).apply_server_side_encryption_by_default[0].kms_master_key_id == aws_kms_key.this.arn && aws_kms_key.this.enable_key_rotation
    error_message = "Cada archivo debe cifrarse con la llave propia de los documentos, que rota."
  }

  assert {
    condition     = aws_s3_bucket_versioning.this.versioning_configuration[0].status == "Enabled"
    error_message = "Un comprobante reemplazado por error debe poder recuperarse."
  }
}

run "solo_acepta_conexiones_cifradas" {
  command = apply

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.bucket.statement :
      sentencia.effect == "Deny" && anytrue([for condicion in sentencia.condition : condicion.variable == "aws:SecureTransport" && contains(condicion.values, "false")])
    ])
    error_message = "El bucket debe rechazar los pedidos sin TLS."
  }
}
