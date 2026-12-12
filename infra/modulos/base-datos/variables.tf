variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: dev, qa o prod. En local se usa el PostgreSQL de Docker, por eso no está en la lista."
  nullable    = false

  validation {
    condition     = contains(["dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser dev, qa o prod."
  }
}

variable "vpc_id" {
  type        = string
  description = "VPC donde vive la base."
  nullable    = false
}

variable "subred_ids" {
  type        = list(string)
  description = "Subredes de datos donde puede quedar la base, sin salida a internet."
  nullable    = false

  validation {
    condition     = length(var.subred_ids) >= 2
    error_message = "La base necesita subredes en al menos dos zonas, porque RDS no acepta menos."
  }
}

variable "grupos_permitidos_ids" {
  type        = map(string)
  description = "Grupos de seguridad que pueden conectarse a PostgreSQL, como el de las tareas de la API, cada uno con un nombre fijo. El nombre va como llave porque el ID recién se conoce al crear el grupo, y Terraform necesita las llaves desde el plan. Mientras no haya ninguno, nadie entra."
  default     = {}
  nullable    = false

  validation {
    condition     = alltrue([for nombre in keys(var.grupos_permitidos_ids) : can(regex("^[a-z][a-z0-9-]*$", nombre))])
    error_message = "El nombre de cada grupo permitido debe ir en minúsculas, con letras, números o guiones."
  }

  validation {
    condition     = length(distinct(values(var.grupos_permitidos_ids))) == length(var.grupos_permitidos_ids)
    error_message = "Un mismo grupo de seguridad no puede aparecer con dos nombres."
  }
}

variable "version_motor" {
  type        = string
  description = "Versión de PostgreSQL. Se queda en la 18, la misma que se usa en local; con solo \"18\", RDS elige la versión menor más reciente."
  default     = "18"
  nullable    = false

  validation {
    condition     = can(regex("^18(\\.[0-9]+)?$", var.version_motor))
    error_message = "La versión debe ser 18 o una versión menor de la 18, como 18.1."
  }
}

variable "clase_instancia" {
  type        = string
  description = "Tamaño de la instancia de RDS, como db.t4g.micro."
  nullable    = false

  validation {
    condition     = startswith(var.clase_instancia, "db.")
    error_message = "La clase debe ser una clase de RDS, que empieza con db."
  }
}

variable "almacenamiento_gb" {
  type        = number
  description = "Tamaño del disco de la base en GB."
  nullable    = false

  validation {
    condition     = var.almacenamiento_gb >= 20
    error_message = "El disco debe tener al menos 20 GB, el mínimo de gp3 en RDS."
  }
}

variable "retencion_respaldos_dias" {
  type        = number
  description = "Días que RDS guarda los respaldos automáticos y permite volver a cualquier momento de ese plazo."
  default     = 7
  nullable    = false

  validation {
    condition     = var.retencion_respaldos_dias >= 1 && var.retencion_respaldos_dias <= 35
    error_message = "Los respaldos deben guardarse entre 1 y 35 días: con 0 RDS los apaga, y no acepta más de 35."
  }
}

variable "multi_az" {
  type        = bool
  description = "Si la base tiene una copia en espera en otra zona, que toma el lugar de la principal si esta cae. Duplica el costo de la instancia."
  default     = false
  nullable    = false
}

variable "proteccion_borrado_habilitada" {
  type        = bool
  description = "Si la base no puede borrarse mientras la protección esté puesta, ni siquiera con Terraform, y si al borrarla queda una copia final. Sin protección, el entorno se puede destruir y volver a crear, como dev cada noche."
  default     = true
  nullable    = false
}

variable "clientes_proxy_ids" {
  type        = map(string)
  description = "Grupos de seguridad que entran a la base por el RDS Proxy, como el de una Lambda, cada uno con un nombre fijo. El proxy reparte pocas conexiones entre muchas Lambdas. Sin clientes no se crea, porque cobra por hora."
  default     = {}
  nullable    = false

  validation {
    condition     = alltrue([for nombre in keys(var.clientes_proxy_ids) : can(regex("^[a-z][a-z0-9-]*$", nombre))])
    error_message = "El nombre de cada cliente del proxy debe ir en minúsculas, con letras, números o guiones."
  }
}

variable "usuarios_proxy" {
  type        = list(string)
  description = "Usuarios de PostgreSQL con los que el proxy entra a la base, el mismo con el que entra cada cliente."
  default     = ["puriy_api"]
  nullable    = false
}
