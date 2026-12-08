variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "duracion_sesion_horas" {
  type        = number
  description = "Horas que una sesión sigue renovando su acceso sin volver a pedir la contraseña. El acceso en sí vence a los 60 minutos y se renueva solo dentro de este tiempo."
  nullable    = false

  validation {
    condition     = var.duracion_sesion_horas >= 1 && var.duracion_sesion_horas <= 720
    error_message = "La sesión debe durar entre 1 y 720 horas."
  }
}

variable "proteccion_borrado_habilitada" {
  type        = bool
  description = "Si AWS impide borrar los grupos de usuarios. Se activa en prod, porque borrarlos elimina todas las cuentas."
  nullable    = false
}
