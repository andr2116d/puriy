variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod. En local KMS corre en LocalStack con el mismo módulo."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "rol_api_arn" {
  type        = string
  description = "Rol de la tarea de la API, el único que cifra y descifra los datos de los pasajeros."
  nullable    = false

  validation {
    condition     = can(regex("^arn:aws:iam::[0-9]{12}:(role/.+|root)$", var.rol_api_arn))
    error_message = "Debe ser el ARN de un rol, o el de la cuenta en local."
  }
}

variable "roles_descifrar_arns" {
  type        = list(string)
  description = "Roles que leen los datos ya cifrados sin cifrar nuevos, como el de la Lambda de comprobantes."
  default     = []
  nullable    = false
}

variable "roles_huella_arns" {
  type        = list(string)
  description = "Roles que calculan la huella de un documento o de un correo sin leer datos cifrados, como el de la Lambda que pasa las compras sin cuenta a una cuenta nueva."
  default     = []
  nullable    = false
}
