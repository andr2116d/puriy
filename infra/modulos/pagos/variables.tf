variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod. En local Secrets Manager y KMS corren en LocalStack con el mismo módulo."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "rol_api_name" {
  type        = string
  description = "Rol de la tarea de la API, que puede leer la llave de la pasarela. En local no hay tarea y va en null."
  default     = null
}

variable "proteccion_borrado_habilitada" {
  type        = bool
  description = "Si el secreto borrado se puede recuperar por 7 días. Sin protección, su nombre queda libre al instante y el entorno se puede destruir y volver a crear, como dev cada noche."
  nullable    = false
}
