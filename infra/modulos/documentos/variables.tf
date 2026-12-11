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

variable "rol_api_arn" {
  type        = string
  description = "Rol de la tarea de la API, que verifica la firma del QR de cada boleto al embarcar. En local, donde la API no corre en AWS, null."
  default     = null

  validation {
    condition     = var.rol_api_arn == null || can(regex("^arn:aws:iam::[0-9]{12}:role/.+$", var.rol_api_arn))
    error_message = "El rol de la API debe ser el ARN de un rol de IAM."
  }
}
