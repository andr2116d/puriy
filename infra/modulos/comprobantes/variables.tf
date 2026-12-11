variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod. En local la Lambda, la cola y el bucket viven en LocalStack."
  nullable    = false
}

variable "codigo" {
  type = object({
    bucket = string
    clave  = string
  })
  description = "Zip de la Lambda emitir-comprobante, que sube el pipeline."
  nullable    = false
}

variable "cola" {
  type = object({
    arn = string
    url = string
  })
  description = "Cola FIFO de comprobantes del tema de ventas: la que dispara la Lambda y donde posterga los reintentos."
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

variable "red" {
  type = object({
    vpc_id     = string
    subred_ids = list(string)
  })
  description = "VPC y subredes privadas donde corre la Lambda para llegar al proxy. En local, null."
  default     = null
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

variable "retencion_logs_dias" {
  type        = number
  description = "Días que se guardan los logs de la Lambda."
  nullable    = false
}

variable "proteccion_borrado_habilitada" {
  type        = bool
  description = "Si el bucket de los comprobantes y la credencial del proveedor quedan protegidos al borrar. Sin protección, el entorno se puede destruir y volver a crear, como dev cada noche y local cada vez que se levanta."
  nullable    = false
}
