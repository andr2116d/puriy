variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: dev, qa o prod. En local la búsqueda va directo a la base, por eso no está en la lista."
  nullable    = false

  validation {
    condition     = contains(["dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser dev, qa o prod."
  }
}

variable "vpc_id" {
  type        = string
  description = "VPC donde vive la caché."
  nullable    = false
}

variable "subred_ids" {
  type        = list(string)
  description = "Subredes de datos donde puede quedar la caché, sin salida a internet."
  nullable    = false

  validation {
    condition     = length(var.subred_ids) >= 2
    error_message = "La caché necesita subredes en al menos dos zonas, para que la réplica quede en otra zona."
  }
}

variable "grupos_permitidos_ids" {
  type        = map(string)
  description = "Grupos de seguridad que pueden conectarse a Valkey, como el de las tareas de la API, cada uno con un nombre fijo. El nombre va como llave porque el ID recién se conoce al crear el grupo, y Terraform necesita las llaves desde el plan. Mientras no haya ninguno, nadie entra."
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
  description = "Versión de Valkey."
  default     = "8.0"
  nullable    = false

  validation {
    condition     = can(regex("^[0-9]+\\.[0-9]+$", var.version_motor))
    error_message = "La versión debe tener la forma mayor.menor, como 8.0."
  }
}

variable "tipo_nodo" {
  type        = string
  description = "Tamaño de cada nodo de ElastiCache, como cache.t4g.micro."
  nullable    = false

  validation {
    condition     = startswith(var.tipo_nodo, "cache.")
    error_message = "El tipo debe ser un tipo de ElastiCache, que empieza con cache."
  }
}

variable "nodos" {
  type        = number
  description = "Cantidad de nodos. Con dos, la réplica queda en otra zona y toma el lugar de la principal si esta cae."
  default     = 1
  nullable    = false

  validation {
    condition     = contains([1, 2], var.nodos)
    error_message = "La caché corre con uno o dos nodos."
  }
}

variable "proteccion_borrado_habilitada" {
  type        = bool
  description = "Si el secreto borrado se puede recuperar por 7 días. Sin protección, su nombre queda libre al instante y el entorno se puede destruir y volver a crear, como dev cada noche."
  nullable    = false
}
