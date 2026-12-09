variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: dev, qa o prod."
  nullable    = false

  validation {
    condition     = contains(["dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser dev, qa o prod; en local no hay respaldos."
  }
}

variable "retencion_diaria_dias" {
  type        = number
  description = "Días que se guarda cada copia diaria. Prod guarda 35; dev y qa menos, porque se pueden rehacer."
  nullable    = false

  validation {
    condition     = var.retencion_diaria_dias >= 1 && var.retencion_diaria_dias == floor(var.retencion_diaria_dias)
    error_message = "La retención diaria debe ser de 1 día o más, en días enteros."
  }
}

variable "retencion_semanal_dias" {
  type        = number
  description = "Días que se guarda cada copia semanal, la de los domingos. Con 0 no hay copia semanal."
  default     = 0
  nullable    = false

  validation {
    condition     = (var.retencion_semanal_dias == 0 || var.retencion_semanal_dias >= 7) && var.retencion_semanal_dias == floor(var.retencion_semanal_dias)
    error_message = "La retención semanal debe ser 0, para no tener copia semanal, o de 7 días o más."
  }
}

variable "region_copia" {
  type        = string
  description = "Otra región donde se guarda también cada copia, para recuperar la base si São Paulo cae. Sin región, las copias quedan solo en São Paulo."
  default     = null

  validation {
    condition     = var.region_copia == null || can(regex("^[a-z]{2}-[a-z]+-[0-9]$", var.region_copia))
    error_message = "La región de la copia debe ser una región de AWS, como us-east-1."
  }
}

variable "proteccion_borrado_habilitada" {
  type        = bool
  description = "Si las bóvedas impiden borrarse mientras tengan copias. Se activa en prod; dev y qa se pueden rehacer."
  default     = true
  nullable    = false
}
