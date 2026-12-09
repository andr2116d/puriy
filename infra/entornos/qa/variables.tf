variable "cuenta_id" {
  type        = string
  description = "Cuenta de AWS de este entorno. Si las credenciales son de otra cuenta, Terraform se detiene sin aplicar nada."
  nullable    = false

  validation {
    condition     = can(regex("^[0-9]{12}$", var.cuenta_id))
    error_message = "El ID de la cuenta de AWS debe tener 12 dígitos."
  }
}

variable "region" {
  type        = string
  description = "Región de AWS de este entorno, por defecto São Paulo."
  default     = "sa-east-1"
  nullable    = false
}

variable "backend_etiqueta" {
  type        = string
  description = "Hash de la carpeta backend, que etiqueta la imagen de la API en ECR y los zips de las funciones. El pipeline lo saca del contenido de la carpeta, así el mismo código siempre tiene la misma etiqueta en los tres entornos."
  nullable    = false

  validation {
    condition     = can(regex("^([0-9a-f]{40}|[0-9a-f]{64})$", var.backend_etiqueta))
    error_message = "La etiqueta debe ser el hash de git de la carpeta backend, con 40 o 64 caracteres hexadecimales."
  }
}
