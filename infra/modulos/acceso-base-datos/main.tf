locals {
  nombre = "${var.proyecto}-${var.entorno}-${var.funcion}"
  variables_entorno = merge({
    BASE_DATOS_HOST    = var.base_datos.host
    BASE_DATOS_NOMBRE  = var.base_datos.nombre
    BASE_DATOS_USUARIO = var.base_datos.usuario
    BASE_DATOS_TLS     = var.base_datos.contrasena == "" ? "true" : "false"
    },
    # Solo en local: en AWS se entra con un token de IAM.
    var.base_datos.contrasena == "" ? {} : { BASE_DATOS_CONTRASENA = var.base_datos.contrasena },
  )
}

data "aws_caller_identity" "this" {}

data "aws_region" "this" {}

data "aws_iam_policy_document" "permisos" {
  statement {
    sid       = "EntrarALaBaseComoPuriyApi"
    actions   = ["rds-db:connect"]
    resources = ["arn:aws:rds-db:${data.aws_region.this.region}:${data.aws_caller_identity.this.account_id}:dbuser:${var.base_datos.resource_id}/${var.base_datos.usuario}"]
  }
}
