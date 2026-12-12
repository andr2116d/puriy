mock_provider "aws" {
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  mock_data "aws_region" {
    defaults = {
      region = "sa-east-1"
    }
  }

  mock_data "aws_caller_identity" {
    defaults = {
      account_id = "123456789012"
    }
  }

  mock_resource "aws_sesv2_configuration_set" {
    defaults = {
      arn = "arn:aws:ses:sa-east-1:123456789012:configuration-set/puriy-project-dev-correo"
    }
  }

  mock_resource "aws_sns_topic" {
    defaults = {
      arn = "arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-correo-rebotes"
    }
  }

  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/11111111-1111-1111-1111-111111111111"
    }
  }

  mock_resource "aws_sesv2_email_identity" {
    defaults = {
      arn = "arn:aws:ses:sa-east-1:123456789012:identity/dev.puriy.andr2116d.online"
      dkim_signing_attributes = {
        tokens = ["uno", "dos", "tres"]
      }
    }
  }
}

variables {
  proyecto     = "puriy-project"
  entorno      = "dev"
  dominio      = "dev.puriy.andr2116d.online"
  zona_id      = "Z0123456789ABCDEFGHIJ"
  rol_api_name = "puriy-project-dev-api-tarea"
}

run "el_correo_sale_del_subdominio_del_entorno" {
  command = plan

  assert {
    condition     = aws_sesv2_email_identity.this.email_identity == "dev.puriy.andr2116d.online"
    error_message = "La identidad de SES debe ser el subdominio del entorno."
  }

  assert {
    condition     = output.remitente == "no-reply@dev.puriy.andr2116d.online"
    error_message = "El remitente debe ser no-reply del subdominio."
  }
}

run "dkim_spf_y_dmarc_quedan_publicados_en_la_zona" {
  command = apply

  assert {
    condition     = length(aws_route53_record.dkim) == 3 && alltrue([for registro in aws_route53_record.dkim : registro.type == "CNAME" && endswith(one(registro.records), ".dkim.amazonses.com")])
    error_message = "Los tres registros DKIM deben apuntar a SES."
  }

  assert {
    condition     = aws_sesv2_email_identity_mail_from_attributes.this[0].mail_from_domain == "correo.dev.puriy.andr2116d.online"
    error_message = "El MAIL FROM debe ser un subdominio propio, así SPF queda alineado con el remitente."
  }

  assert {
    condition     = one(aws_route53_record.mail_from_mx[0].records) == "10 feedback-smtp.sa-east-1.amazonses.com"
    error_message = "El MX del MAIL FROM debe apuntar a SES de la región."
  }

  assert {
    condition     = one(aws_route53_record.mail_from_spf[0].records) == "v=spf1 include:amazonses.com ~all"
    error_message = "El SPF del MAIL FROM debe autorizar solo a SES."
  }

  assert {
    condition     = startswith(one(aws_route53_record.dmarc[0].records), "v=DMARC1; p=quarantine")
    error_message = "DMARC debe pedir que los correos falsos vayan a cuarentena."
  }
}

run "la_api_solo_manda_desde_su_remitente" {
  command = plan

  assert {
    condition = alltrue([
      for sentencia in data.aws_iam_policy_document.enviar.statement :
      !contains(sentencia.resources, "*") && alltrue([for accion in sentencia.actions : !strcontains(accion, "*")])
    ])
    error_message = "El permiso de envío no debe tener comodines."
  }

  assert {
    condition     = one(data.aws_iam_policy_document.enviar.statement[0].condition[*].values[0]) == "no-reply@dev.puriy.andr2116d.online"
    error_message = "La API solo debe poder mandar como no-reply."
  }

  assert {
    condition     = aws_iam_role_policy.enviar[0].role == "puriy-project-dev-api-tarea"
    error_message = "El permiso de envío debe quedar en el rol de la tarea de la API."
  }
}

run "en_local_no_hay_zona_ni_rol" {
  command = plan

  variables {
    entorno      = "local"
    dominio      = "puriy.local"
    zona_id      = null
    rol_api_name = null
  }

  assert {
    condition     = length(aws_route53_record.dkim) == 0 && length(aws_sesv2_email_identity_mail_from_attributes.this) == 0
    error_message = "Sin zona no se publican registros DNS."
  }

  assert {
    condition     = length(aws_iam_role_policy.enviar) == 0
    error_message = "Sin rol de la API no se crea el permiso."
  }
}

run "los_correos_salen_por_un_configuration_set_que_exige_tls" {
  command = plan

  assert {
    condition     = aws_sesv2_configuration_set.this.configuration_set_name == "puriy-project-dev-correo"
    error_message = "El configuration set debe llamarse como el entorno, porque el pipeline solo administra los puriy-project-<entorno>-*."
  }

  assert {
    condition     = aws_sesv2_configuration_set.this.delivery_options[0].tls_policy == "REQUIRE"
    error_message = "Un correo con boletos y datos del viaje no debe salir sin TLS hacia el servidor del pasajero."
  }

  assert {
    condition     = toset(aws_sesv2_configuration_set.this.suppression_options[0].suppressed_reasons) == toset(["BOUNCE", "COMPLAINT"])
    error_message = "SES debe dejar de mandar a una dirección que rebotó o se quejó, para no dañar la reputación del dominio."
  }

  assert {
    condition     = aws_sesv2_configuration_set.this.reputation_options[0].reputation_metrics_enabled == true
    error_message = "El configuration set debe medir la tasa de rebotes y quejas del dominio."
  }
}

run "rebotes_y_quejas_llegan_a_un_tema_cifrado" {
  command = apply

  assert {
    condition     = toset(aws_sesv2_configuration_set_event_destination.rebotes.event_destination[0].matching_event_types) == toset(["BOUNCE", "COMPLAINT"]) && aws_sesv2_configuration_set_event_destination.rebotes.event_destination[0].enabled == true
    error_message = "El configuration set debe avisar los rebotes y las quejas, y nada más."
  }

  assert {
    condition     = aws_sesv2_configuration_set_event_destination.rebotes.event_destination[0].sns_destination[0].topic_arn == aws_sns_topic.rebotes.arn
    error_message = "Los avisos deben llegar al tema de rebotes del entorno."
  }

  assert {
    condition     = aws_sns_topic.rebotes.name == "puriy-project-dev-correo-rebotes" && aws_sns_topic.rebotes.kms_master_key_id == aws_kms_key.rebotes.arn
    error_message = "El tema de rebotes debe llamarse como el entorno y cifrarse con su propia llave: lleva las direcciones de los pasajeros."
  }

  assert {
    condition     = output.tema_rebotes_arn == aws_sns_topic.rebotes.arn && output.configuration_set_name == "puriy-project-dev-correo"
    error_message = "El módulo debe entregar el tema de rebotes y el configuration set."
  }
}

run "solo_ses_publica_en_el_tema_y_usa_su_llave" {
  command = apply

  assert {
    condition = alltrue([
      for sentencia in data.aws_iam_policy_document.tema_rebotes.statement :
      sentencia.actions == toset(["sns:Publish"]) && alltrue([for p in sentencia.principals : p.type == "Service" && p.identifiers == toset(["ses.amazonaws.com"])])
    ])
    error_message = "Solo SES debe poder publicar en el tema de rebotes."
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.tema_rebotes.statement : anytrue([
        for c in sentencia.condition : c.variable == "aws:SourceArn" && c.values == tolist([aws_sesv2_configuration_set.this.arn])
      ])
    ])
    error_message = "SES solo debe publicar en nombre del configuration set del entorno."
  }

  assert {
    condition = anytrue([
      for sentencia in data.aws_iam_policy_document.llave_rebotes.statement :
      sentencia.actions == toset(["kms:Decrypt", "kms:GenerateDataKey"]) && anytrue([for p in sentencia.principals : p.identifiers == toset(["ses.amazonaws.com"])])
    ])
    error_message = "SES debe poder cifrar lo que publica en el tema, y nada más con la llave."
  }
}

run "la_api_puede_mandar_por_el_configuration_set" {
  command = apply

  assert {
    condition     = contains(data.aws_iam_policy_document.enviar.statement[0].resources, aws_sesv2_configuration_set.this.arn)
    error_message = "SES pide permiso sobre el configuration set además de la identidad cuando un correo sale por él."
  }

  assert {
    condition     = output.permisos_enviar_json == data.aws_iam_policy_document.enviar.json
    error_message = "El módulo debe entregar la política de envío, para dársela a la Lambda que manda los boletos."
  }
}
