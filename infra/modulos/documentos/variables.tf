variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod. En local el bucket y el secreto viven en LocalStack."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "proteccion_borrado_habilitada" {
  type        = bool
  description = "Si Terraform se niega a borrar el bucket con comprobantes y si el secreto borrado se puede recuperar por 7 días. Sin protección, el entorno se puede destruir y volver a crear, como dev cada noche y local cada vez que se levanta."
  nullable    = false
}
