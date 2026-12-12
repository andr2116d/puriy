output "email_identity_arn" {
  description = "ARN de la identidad de SES del dominio. Cognito la usa para mandar sus correos desde el mismo dominio."
  value       = aws_sesv2_email_identity.this.arn
}

output "remitente" {
  description = "Dirección desde la que salen los correos del entorno."
  value       = "no-reply@${aws_sesv2_email_identity.this.email_identity}"
}

output "configuration_set_name" {
  description = "Configuration set por el que salen los correos de la venta: exige TLS y avisa los rebotes y las quejas."
  value       = aws_sesv2_configuration_set.this.configuration_set_name
}

output "tema_rebotes_arn" {
  description = "Tema de SNS donde SES avisa los rebotes y las quejas de los correos del entorno."
  value       = aws_sns_topic.rebotes.arn
}

output "llave_rebotes_arn" {
  description = "Llave que cifra el tema de rebotes, para quien se suscribe a leerlos."
  value       = aws_kms_key.rebotes.arn
}

output "permisos_enviar_json" {
  description = "Política para mandar correos como no-reply por la identidad y el configuration set del entorno."
  value       = data.aws_iam_policy_document.enviar.json
}
