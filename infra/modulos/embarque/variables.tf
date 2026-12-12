variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "funcion_arn" {
  type        = string
  description = "ARN de la Lambda generar-manifiesto, que el horario invoca cada 5 minutos para cerrar los embarques vencidos."
  nullable    = false

  validation {
    condition     = can(regex("^arn:aws:lambda:[a-z0-9-]+:[0-9]{12}:function:.+$", var.funcion_arn))
    error_message = "La función debe ser el ARN de una Lambda."
  }
}