# Con el provider simulado, la política se arma igual pero sin credenciales ni costo.
mock_provider "aws" {}

variables {
  documentos = {
    bucket_id          = "puriy-project-dev-documentos-123456789012"
    permisos_leer_json = "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Sid\":\"LeerLosBoletosYLosComprobantes\",\"Effect\":\"Allow\",\"Action\":\"s3:GetObject\",\"Resource\":\"arn:aws:s3:::puriy-project-dev-documentos-123456789012/boletos/*\"}]}"
  }
  correo = {
    remitente              = "no-reply@dev.puriy.andr2116d.online"
    configuration_set_name = "puriy-project-dev-correo"
    permisos_enviar_json   = "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Sid\":\"MandarComoNoReply\",\"Effect\":\"Allow\",\"Action\":\"ses:SendEmail\",\"Resource\":\"arn:aws:ses:sa-east-1:123456789012:identity/dev.puriy.andr2116d.online\"}]}"
  }
  llave_datos = {
    alias = "alias/puriy-project-dev-datos-personales"
    arn   = "arn:aws:kms:sa-east-1:123456789012:key/11111111-1111-1111-1111-111111111111"
  }
}

run "la_lambda_lee_los_documentos_manda_el_correo_y_descifra_los_datos" {
  command = plan

  assert {
    condition     = data.aws_iam_policy_document.permisos.source_policy_documents == tolist([var.documentos.permisos_leer_json, var.correo.permisos_enviar_json])
    error_message = "La política debe juntar la lectura de los documentos con el envío por SES."
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.permisos.statement :
      sentencia.actions == toset(["kms:Decrypt"]) && sentencia.resources == toset([var.llave_datos.arn])
    ])
    error_message = "La Lambda debe descifrar el contacto y los datos de los pasajeros, y nada más con esa llave."
  }
}

run "la_lambda_recibe_el_bucket_la_llave_y_el_remitente" {
  command = plan

  assert {
    condition = jsonencode(output.variables_entorno) == jsonencode({
      BUCKET_DOCUMENTOS      = "puriy-project-dev-documentos-123456789012"
      CORREO_CONFIGURACION   = "puriy-project-dev-correo"
      CORREO_REMITENTE       = "no-reply@dev.puriy.andr2116d.online"
      LLAVE_DATOS_PERSONALES = "alias/puriy-project-dev-datos-personales"
    })
    error_message = "Las variables deben ser las que lee la Lambda enviar-correo."
  }
}

run "sin_configuration_set_no_se_pasa_la_variable" {
  command = plan

  variables {
    correo = {
      remitente              = "no-reply@puriy.local"
      configuration_set_name = null
      permisos_enviar_json   = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  assert {
    condition     = !contains(keys(output.variables_entorno), "CORREO_CONFIGURACION")
    error_message = "En local no hay configuration set y la Lambda manda sin él."
  }
}
