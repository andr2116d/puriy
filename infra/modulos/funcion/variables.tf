variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod. En local la función corre en LocalStack."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "nombre" {
  type        = string
  description = "Nombre corto de la función, el mismo de su carpeta en backend/cmd, como redimensionar-foto."
  nullable    = false

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{2,39}$", var.nombre))
    error_message = "El nombre debe ir en minúsculas, con números o guiones, empezar con una letra y tener entre 3 y 40 caracteres."
  }
}

variable "descripcion" {
  type        = string
  description = "Qué hace la función, tal como se ve en la consola de AWS."
  nullable    = false
}

variable "codigo_bucket" {
  type        = string
  description = "Bucket de artefactos donde el pipeline deja el zip de cada función."
  nullable    = false
}

variable "codigo_clave" {
  type        = string
  description = "Ruta del zip dentro del bucket de artefactos. Lleva el hash del backend, así cada versión del código tiene su propio zip."
  nullable    = false

  validation {
    condition     = endswith(var.codigo_clave, ".zip")
    error_message = "La clave debe apuntar a un zip, porque Lambda solo recibe el binario bootstrap dentro de uno."
  }
}

variable "memoria_mb" {
  type        = number
  description = "Memoria de la función en MB. Lambda le da más CPU mientras más memoria tiene."
  default     = 128
  nullable    = false

  validation {
    condition     = var.memoria_mb >= 128 && var.memoria_mb <= 10240 && floor(var.memoria_mb) == var.memoria_mb
    error_message = "La memoria debe ser un número entero entre 128 y 10240 MB, lo que acepta Lambda."
  }
}

variable "tiempo_limite_segundos" {
  type        = number
  description = "Segundos que la función puede tardar antes de que Lambda la corte."
  default     = 30
  nullable    = false

  validation {
    condition     = var.tiempo_limite_segundos >= 1 && var.tiempo_limite_segundos <= 900 && floor(var.tiempo_limite_segundos) == var.tiempo_limite_segundos
    error_message = "El tiempo límite debe estar entre 1 y 900 segundos, lo que acepta Lambda."
  }
}

variable "variables_entorno" {
  type        = map(string)
  description = "Variables de entorno de la función, como el bucket donde trabaja. Van cifradas, aunque los secretos igual se leen de Secrets Manager."
  default     = {}
  nullable    = false
}

variable "permisos" {
  type = list(object({
    sid       = string
    actions   = list(string)
    resources = list(string)
  }))
  description = "Permisos que la función necesita además de escribir sus logs y su cola de errores, con las acciones y los ARN exactos."
  default     = []
  nullable    = false

  validation {
    condition     = alltrue([for permiso in var.permisos : alltrue([for accion in permiso.actions : !endswith(accion, "*")]) && !contains(permiso.resources, "*")])
    error_message = "Los permisos no pueden usar comodines en las acciones ni * como recurso."
  }
}

variable "retencion_logs_dias" {
  type        = number
  description = "Días que se guardan los logs de la función."
  nullable    = false

  validation {
    condition     = contains([1, 3, 5, 7, 14, 30, 60, 90, 120, 150, 180, 365, 400, 545, 731, 1096, 1827, 2192, 2557, 2922, 3288, 3653], var.retencion_logs_dias)
    error_message = "La retención debe ser uno de los valores que acepta CloudWatch Logs."
  }
}
