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

variable "cidr" {
  type        = string
  description = "Rango de direcciones de la VPC. Cada entorno usa uno distinto para poder conectarlos más adelante sin choques."
  nullable    = false

  validation {
    condition     = can(cidrnetmask(var.cidr)) && tonumber(split("/", var.cidr)[1]) <= 16
    error_message = "El rango de la VPC debe ser un CIDR válido de /16 o más grande."
  }
}

variable "zonas" {
  type        = list(string)
  description = "Zonas de disponibilidad. Con dos o más, la caída de una zona no deja al sistema sin servicio."
  nullable    = false

  validation {
    condition     = length(var.zonas) >= 2 && length(var.zonas) <= 3
    error_message = "La red necesita entre dos y tres zonas de disponibilidad."
  }
}

variable "nat_habilitado" {
  type        = bool
  description = "Si las subredes privadas salen a internet por un NAT. Se apaga mientras nada en la red lo necesite, porque el NAT cobra por hora aunque no pase tráfico."
  nullable    = false
}

variable "nat_por_zona" {
  type        = bool
  description = "Si cada zona tiene su propio NAT. Con uno solo cuesta menos, aunque si cae su zona las subredes privadas se quedan sin salida."
  default     = false
  nullable    = false
}

variable "puertos_datos" {
  type        = list(number)
  description = "Puertos que la capa de datos acepta desde la VPC: PostgreSQL y Valkey."
  default     = [5432, 6379]
  nullable    = false
}

variable "dominios_externos" {
  type        = list(string)
  description = "Dominios fuera de AWS que la red puede resolver, como la API de la pasarela de pago. Cualquier otro dominio externo se bloquea."
  default     = []
  nullable    = false
}

variable "servicios_privados" {
  type        = set(string)
  description = "Servicios de AWS a los que se llega por un endpoint privado dentro de la VPC (ecr.api, logs, secretsmanager…), sin pasar por internet."
  default     = []
  nullable    = false
}

variable "endpoints_por_zona" {
  type        = bool
  description = "Si cada endpoint privado está en todas las zonas. En una sola cuesta la mitad, aunque si cae esa zona los servicios privados dejan de responder."
  default     = true
  nullable    = false
}

variable "retencion_logs_dias" {
  type        = number
  description = "Días que se guardan los registros del tráfico de la red."
  default     = 365
  nullable    = false

  validation {
    condition     = contains([1, 3, 5, 7, 14, 30, 60, 90, 120, 150, 180, 365, 400, 545, 731, 1096, 1827, 2192, 2557, 2922, 3288, 3653], var.retencion_logs_dias)
    error_message = "La retención debe ser uno de los valores que acepta CloudWatch Logs."
  }
}
