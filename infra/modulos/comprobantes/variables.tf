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
  description = "VPC donde corre la Lambda. Es un objeto y no el ID suelto porque Terraform debe saber desde el plan si hay red, aunque el ID de la VPC todavía no exista. En local, null, y la Lambda no tiene grupo de seguridad."
  default     = null
}

variable "proxy_grupo_seguridad_id" {
  type        = string
  description = "Grupo de seguridad del RDS Proxy, el único lugar de la VPC al que llega la Lambda. Va aparte de la red porque el proxy también deja entrar al grupo de la Lambda. En local, null."
  default     = null
}
