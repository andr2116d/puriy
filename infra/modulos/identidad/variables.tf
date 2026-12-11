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

variable "correo" {
  type = object({
    email_identity_arn = string
    remitente          = string
  })
  description = "Identidad de SES del dominio del entorno y su remitente. Con ella Cognito manda sus correos, como el de la contraseña olvidada, desde el dominio y sin el límite diario de su propio correo. Sin identidad, null."
  default     = null
}

variable "funcion_confirmacion_arn" {
  type        = string
  description = "Lambda que Cognito llama al confirmarse una cuenta de pasajero, para crear su perfil y avisar que se confirmó. Sin disparador, null."
  default     = null
}

variable "rol_api_name" {
  type        = string
  description = "Rol de la tarea de la API, que confirma a los pasajeros cuando escriben su código. En local no hay tarea y va en null."
  default     = null
}

variable "red" {
  type = object({
    vpc_id = string
  })
  description = "VPC donde corre el disparador, que llega a la base por el RDS Proxy. En local corre en la red de compose y va en null."
  default     = null
}

variable "proxy_grupo_seguridad_id" {
  type        = string
  description = "Grupo de seguridad del RDS Proxy, el único destino de PostgreSQL del disparador. Va junto con la red."
  default     = null

  validation {
    condition     = (var.red == null) == (var.proxy_grupo_seguridad_id == null)
    error_message = "La red y el grupo de seguridad del proxy van juntos."
  }
}

variable "llave_datos_arn" {
  type        = string
  description = "Llave de KMS que cifra los datos de los pasajeros. El disparador solo la usa para descifrar el documento del registro. Sin disparador, null."
  default     = null
}
