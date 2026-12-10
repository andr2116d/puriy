variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod. En local SNS y SQS corren en LocalStack con el mismo módulo."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "tema" {
  type        = string
  description = "Nombre del tema de eventos, como ventas o salidas."
  nullable    = false

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{1,30}$", var.tema))
    error_message = "El tema debe ir en minúsculas, con guiones y sin espacios."
  }
}

variable "colas" {
  type = map(object({
    tipos_evento         = optional(list(string), [])
    intentos_maximos     = optional(number, 5)
    visibilidad_segundos = optional(number, 60)
  }))
  description = "Un consumidor por cola, como generar-boleto. tipos_evento filtra qué eventos recibe (vacío: todos); intentos_maximos son las veces que se reintenta antes de la cola de errores; visibilidad_segundos debe ser mayor al tiempo límite de su Lambda."
  default     = {}
  nullable    = false

  validation {
    condition     = alltrue([for nombre, cola in var.colas : can(regex("^[a-z][a-z0-9-]{2,40}$", nombre)) && cola.intentos_maximos >= 1 && cola.intentos_maximos <= 1000 && cola.visibilidad_segundos >= 0 && cola.visibilidad_segundos <= 43200])
    error_message = "Cada cola debe tener un nombre en minúsculas con guiones, entre 1 y 1000 intentos y una visibilidad de 0 a 43200 segundos."
  }
}

variable "acciones_alarma" {
  type        = list(string)
  description = "A quién avisa la alarma de cada cola de errores, como un tema SNS de alertas. Vacía, la alarma igual cambia de estado y se ve en CloudWatch."
  default     = []
  nullable    = false
}
