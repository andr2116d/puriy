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

variable "ids_fijos" {
  type = map(object({
    user_pool = string
    cliente   = string
  }))
  description = "IDs fijos para el grupo de usuarios y el cliente web de pasajeros o del personal. Solo LocalStack los respeta, así la API y la web locales los conocen antes de crear nada; en AWS los elige AWS."
  default     = {}
  nullable    = false

  validation {
    condition     = length(var.ids_fijos) == 0 || var.entorno == "local"
    error_message = "Los IDs fijos solo se usan en el entorno local."
  }

  validation {
    condition     = alltrue([for nombre in keys(var.ids_fijos) : contains(["pasajeros", "personal"], nombre)])
    error_message = "Los IDs fijos solo pueden ser de pasajeros o del personal."
  }

  validation {
    condition = alltrue([
      for ids in values(var.ids_fijos) :
      can(regex("^[a-z]{2}-[a-z]+-[0-9]_[A-Za-z0-9]+$", ids.user_pool)) && can(regex("^[a-z0-9]+$", ids.cliente))
    ])
    error_message = "El ID del grupo de usuarios debe tener la forma región_código, y el del cliente solo letras minúsculas y números."
  }
}
