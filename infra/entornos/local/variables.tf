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
