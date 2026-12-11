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

variable "llave_huella" {
  type = object({
    alias = string
    arn   = string
  })
  description = "Llave HMAC de KMS que calcula la huella del correo y del documento, la misma con la que la API las guardó al vender."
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
