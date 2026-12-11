variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod."
  nullable    = false
}

variable "funcion" {
  type        = string
  description = "Nombre de la Lambda que entra a la base, como emitir-comprobante. Va en el nombre de su grupo de seguridad."
  nullable    = false

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{2,40}$", var.funcion))
    error_message = "El nombre de la Lambda debe ir en minúsculas, con guiones y sin espacios."
  }
}

variable "base_datos" {
  type = object({
    host               = string
    resource_id        = string
    nombre             = optional(string, "puriy")
    usuario            = optional(string, "puriy_api")
    contrasena         = optional(string, "")
    grupo_seguridad_id = optional(string)
  })
  description = "Dónde entra la Lambda a PostgreSQL. En AWS es el RDS Proxy, con su ID para el permiso de IAM y su grupo de seguridad. En local es el contenedor, con la contraseña de prueba y sin TLS."
  nullable    = false
}

variable "red" {
  type = object({
    vpc_id = string
  })
  description = "VPC donde corre la Lambda para llegar al proxy. Es un objeto y no el ID suelto porque Terraform debe saber desde el plan si hay red, aunque el ID de la VPC todavía no exista. En local, null, y la Lambda no tiene grupo de seguridad."
  default     = null
}
