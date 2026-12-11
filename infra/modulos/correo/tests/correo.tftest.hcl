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
