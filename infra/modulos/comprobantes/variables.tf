variable "cola" {
  type = object({
    arn = string
    url = string
  })
  description = "Cola FIFO de comprobantes del tema de ventas, donde la Lambda posterga los reintentos."
  nullable    = false
}

variable "acceso_base_datos" {
  type = object({
    permisos_json     = string
    variables_entorno = map(string)
  })
  description = "Permiso y variables con los que la Lambda entra a PostgreSQL, que da el módulo acceso-base-datos."
  nullable    = false
}

variable "llave_datos" {
  type = object({
    alias = string
    arn   = string
  })
  description = "Llave de KMS que cifra los datos de los pasajeros y el contacto de la compra."
  nullable    = false
}

variable "variables_extra" {
  type        = map(string)
  description = "Variables de entorno que solo hacen falta en un entorno, como la dirección de LocalStack."
  default     = {}
  nullable    = false
}

variable "proveedor_caido" {
  type        = bool
  description = "Si el proveedor simulado responde 503, para ver los reintentos y la alarma."
  default     = false
  nullable    = false
}

variable "documentos" {
  type = object({
    bucket_id             = string
    secreto_proveedor_arn = string
    permisos_emitir_json  = string
  })
  description = "Bucket de los documentos, credencial del proveedor y permisos para emitir, que da el módulo documentos."
  nullable    = false
}
