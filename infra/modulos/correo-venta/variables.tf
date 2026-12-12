variable "documentos" {
  type = object({
    bucket_id          = string
    permisos_leer_json = string
  })
  description = "Bucket de los documentos y permiso para leer los boletos y los comprobantes, que da el módulo documentos."
  nullable    = false
}

variable "correo" {
  type = object({
    remitente              = string
    configuration_set_name = optional(string)
    permisos_enviar_json   = string
  })
  description = "Remitente, configuration set y permiso para mandar correos, que da el módulo correo. En local no hay configuration set y va en null."
  nullable    = false
}

variable "llave_datos" {
  type = object({
    alias = string
    arn   = string
  })
  description = "Llave de KMS que cifra el contacto de la compra y los datos de los pasajeros."
  nullable    = false
}
