variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: dev, qa o prod. En local la API corre en Docker Compose con la misma imagen, por eso no está en la lista."
  nullable    = false

  validation {
    condition     = contains(["dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser dev, qa o prod."
  }
}

variable "vpc_id" {
  type        = string
  description = "VPC donde corre la API."
  nullable    = false
}

variable "subred_ids" {
  type        = list(string)
  description = "Subredes privadas donde quedan el balanceador y las tareas, sin IP pública."
  nullable    = false

  validation {
    condition     = length(var.subred_ids) >= 2
    error_message = "La API necesita subredes en al menos dos zonas, porque el balanceador no acepta menos."
  }
}

variable "dominio" {
  type        = string
  description = "Nombre con el que CloudFront llama al balanceador. No se publica: solo sirve para que el certificado coincida."
  nullable    = false

  validation {
    condition     = endswith(var.dominio, ".puriy.andr2116d.online")
    error_message = "El dominio debe estar dentro de puriy.andr2116d.online, la zona donde se valida el certificado."
  }
}

variable "zona_id" {
  type        = string
  description = "Zona de Route 53 de Puriy, donde se valida el certificado del balanceador."
  nullable    = false
}

variable "grupos_permitidos_ids" {
  type        = set(string)
  description = "Grupos de seguridad que pueden llegar al balanceador, como el de CloudFront. Mientras la lista esté vacía, nadie entra."
  default     = []
  nullable    = false
}

variable "proteccion_borrado_habilitada" {
  type        = bool
  description = "Si AWS impide borrar el balanceador. Se activa en prod, porque sin él la API queda fuera de servicio."
  nullable    = false
}
