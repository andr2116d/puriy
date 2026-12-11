variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod. En local SES corre en LocalStack, que guarda los correos en lugar de mandarlos."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "dominio" {
  type        = string
  description = "Dominio desde el que salen los correos del entorno, como dev.puriy.andr2116d.online."
  nullable    = false

  validation {
    condition     = can(regex("^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$", var.dominio))
    error_message = "El dominio debe ir en minúsculas, sin protocolo ni barras."
  }
}

variable "zona_id" {
  type        = string
  description = "Zona de Route 53 donde se publican DKIM, SPF y DMARC. En local no hay zona y va en null."
  default     = null
}

variable "rol_api_name" {
  type        = string
  description = "Rol de la tarea de la API, que manda los códigos para confirmar el correo. En local no hay tarea y va en null."
  default     = null
}
