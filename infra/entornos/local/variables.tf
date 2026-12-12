variable "region" {
  type        = string
  description = "Región que simula LocalStack, la misma que se usa en AWS."
  default     = "sa-east-1"
  nullable    = false
}

variable "carpeta_funciones" {
  type        = string
  description = "Carpeta con el zip de cada función, que deja el servicio funciones de Docker Compose."
  default     = "/funciones"
  nullable    = false
}

variable "proveedor_caido" {
  type        = bool
  description = "Si el proveedor simulado de comprobantes responde 503, para ver en local los reintentos, la cola de errores y la alarma."
  default     = false
  nullable    = false
}

variable "pasarela_consulta" {
  type        = string
  description = "Lo que responde la pasarela simulada al consultar un cobro en revisión: aprobado, rechazado o sin_cobro. Sirve para ver en local cada camino de la conciliación."
  default     = "aprobado"
  nullable    = false

  validation {
    condition     = contains(["aprobado", "rechazado", "sin_cobro"], var.pasarela_consulta)
    error_message = "La pasarela simulada solo responde aprobado, rechazado o sin_cobro."
  }
}
