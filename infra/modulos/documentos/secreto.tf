locals {
  # El proveedor es simulado, así que su credencial se inventa. Con la credencial real se subiría
  # este número después de escribirla, para que Terraform no la reemplace.
  version_credencial = 1
}

resource "aws_secretsmanager_secret" "proveedor" {
  #checkov:skip=CKV2_AWS_57:la rota quien administra la cuenta del proveedor; AWS no puede pedirle una credencial nueva
  name        = "${var.proyecto}-${var.entorno}-proveedor-comprobantes"
  description = "Credencial del proveedor de comprobantes electrónicos de ${var.entorno}."
  kms_key_id  = aws_kms_key.this.arn
  # Sin protección el entorno se vuelve a crear seguido y el nombre debe quedar libre de inmediato.
  recovery_window_in_days = var.proteccion_borrado_habilitada ? 7 : 0

  tags = {
    Name = "${var.proyecto}-${var.entorno}-proveedor-comprobantes"
  }
}

# La credencial nace aquí y va al secreto sin pasar por el plan ni quedar en el estado.
ephemeral "aws_secretsmanager_random_password" "proveedor" {
  password_length     = 32
  exclude_punctuation = true
}

resource "aws_secretsmanager_secret_version" "proveedor" {
  secret_id                = aws_secretsmanager_secret.proveedor.id
  secret_string_wo         = "token_simulado_${ephemeral.aws_secretsmanager_random_password.proveedor.random_password}"
  secret_string_wo_version = local.version_credencial
}
