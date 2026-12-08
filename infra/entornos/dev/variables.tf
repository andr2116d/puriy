variable "cuenta_id" {
  type        = string
  description = "Cuenta de AWS de este entorno. Si las credenciales son de otra cuenta, Terraform se detiene sin aplicar nada."
  nullable    = false

  validation {
    condition     = can(regex("^[0-9]{12}$", var.cuenta_id))
    error_message = "El ID de la cuenta de AWS debe tener 12 dígitos."
  }
}

variable "region" {
  type        = string
  description = "Región de AWS de este entorno, por defecto São Paulo."
  default     = "sa-east-1"
  nullable    = false
}
