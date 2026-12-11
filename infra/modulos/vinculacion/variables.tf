variable "llave_huella" {
  type = object({
    alias = string
    arn   = string
  })
  description = "Llave HMAC de KMS que calcula la huella del correo y del documento, la misma con la que la API las guardó al vender."
  nullable    = false
}
