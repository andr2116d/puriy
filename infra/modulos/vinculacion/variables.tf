variable "acceso_base_datos" {
  type = object({
    permisos_json     = string
    variables_entorno = map(string)
  })
  description = "Permiso y variables con los que la Lambda entra a PostgreSQL, que da el módulo acceso-base-datos."
  nullable    = false
}

variable "llave_huella" {
  type = object({
    alias = string
    arn   = string
  })
  description = "Llave HMAC de KMS que calcula la huella del correo y del documento, la misma con la que la API las guardó al vender."
  nullable    = false
}

variable "variables_extra" {
  type        = map(string)
  description = "Variables de entorno que solo hacen falta en un entorno, como la dirección de LocalStack."
  default     = {}
  nullable    = false
}
