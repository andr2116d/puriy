variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod. En local AppSync Events corre en LocalStack con el mismo módulo."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "region" {
  type        = string
  description = "Región del grupo de usuarios cuyos tokens permiten suscribirse."
  nullable    = false
}

variable "user_pool_id" {
  type        = string
  description = "Grupo de usuarios de Cognito de los pasajeros. Con su token, el navegador escucha los cambios de una salida."
  nullable    = false
}

variable "cola_arn" {
  type        = string
  description = "Cola FIFO con los cambios de asientos, que lee la Lambda publicar-asientos."
  nullable    = false
}

variable "funcion_publicar_asientos" {
  type        = string
  description = "ARN de la Lambda publicar-asientos, la única que publica en los canales."
  nullable    = false
}
