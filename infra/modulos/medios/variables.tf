variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod. En local el bucket y la distribución viven en LocalStack."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "web_acl_arn" {
  type        = string
  description = "WAF de CloudFront del entorno, del módulo proteccion, por donde pasa cada pedido de una foto. Es obligatorio: la distribución no se crea sin él."
  nullable    = false

  validation {
    condition     = can(regex("^arn:aws:wafv2:us-east-1:[0-9]{12}:global/webacl/", var.web_acl_arn))
    error_message = "El WAF debe ser de alcance CLOUDFRONT, en us-east-1; uno regional no se puede asociar a la distribución."
  }
}

variable "funcion_redimensionar_arn" {
  type        = string
  description = "Función que crea los tamaños de cada foto nueva. El bucket la dispara cuando llega una foto a originales/."
  nullable    = false
}

variable "origenes_permitidos" {
  type        = list(string)
  description = "Direcciones de la web desde donde el navegador sube las fotos con el enlace firmado que da la API."
  nullable    = false

  validation {
    condition     = length(var.origenes_permitidos) > 0 && alltrue([for origen in var.origenes_permitidos : startswith(origen, "https://") || startswith(origen, "http://localhost:")])
    error_message = "Cada origen debe usar https://, salvo la web local en http://localhost."
  }
}

variable "rol_subida_name" {
  type        = string
  description = "Rol que firma los enlaces para subir fotos, el de la tarea de la API. Recibe permiso solo para subir originales. Queda vacío en local, donde la API no corre en AWS."
  default     = null
}

variable "proteccion_borrado_habilitada" {
  type        = bool
  description = "Si Terraform se niega a borrar el bucket mientras tenga archivos. Sin protección, el entorno se puede destruir y volver a crear, como dev cada noche."
  nullable    = false
}
