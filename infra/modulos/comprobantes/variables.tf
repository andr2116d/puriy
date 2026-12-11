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

variable "cola" {
  type = object({
    arn = string
    url = string
  })
  description = "Cola FIFO de comprobantes del tema de ventas, donde la Lambda posterga los reintentos."
  nullable    = false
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

variable "llave_datos" {
  type = object({
    alias = string
    arn   = string
  })
  description = "Llave de KMS que cifra los datos de los pasajeros y el contacto de la compra."
  nullable    = false
}

variable "variables_extra" {
  type        = map(string)
  description = "Variables de entorno que solo hacen falta en un entorno, como la dirección de LocalStack."
  default     = {}
  nullable    = false
}

variable "proveedor_caido" {
  type        = bool
  description = "Si el proveedor simulado responde 503, para ver los reintentos y la alarma."
  default     = false
  nullable    = false
}

variable "documentos" {
  type = object({
    bucket_id             = string
    secreto_proveedor_arn = string
    permisos_emitir_json  = string
  })
  description = "Bucket de los documentos, credencial del proveedor y permisos para emitir, que da el módulo documentos."
  nullable    = false
}

variable "red" {
  type = object({
    vpc_id = string
  })
  description = "VPC donde corre la Lambda para llegar al proxy. Es un objeto y no el ID suelto porque Terraform debe saber desde el plan si hay red, aunque el ID de la VPC todavía no exista. En local, null, y la Lambda no tiene grupo de seguridad."
  default     = null
}
