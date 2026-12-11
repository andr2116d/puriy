variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: dev, qa o prod. En local la web corre en el servidor de Vite, por eso no está en la lista."
  nullable    = false

  validation {
    condition     = contains(["dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser dev, qa o prod."
  }
}

variable "dominio" {
  type        = string
  description = "Dominio donde responde la web, como dev.puriy.andr2116d.online; prod usa la raíz de la zona."
  nullable    = false

  validation {
    condition     = var.dominio == "puriy.andr2116d.online" || endswith(var.dominio, ".puriy.andr2116d.online")
    error_message = "El dominio debe estar dentro de puriy.andr2116d.online, la zona donde se valida el certificado."
  }
}

variable "zona_id" {
  type        = string
  description = "Zona de Route 53 de Puriy, donde se valida el certificado y apunta el dominio."
  nullable    = false
}

variable "web_acl_arn" {
  type        = string
  description = "WAF de CloudFront por el que pasa todo pedido a la web y a la API. Es obligatorio: la distribución no se crea sin él."
  nullable    = false

  validation {
    condition     = can(regex("^arn:aws:wafv2:us-east-1:[0-9]{12}:global/webacl/", var.web_acl_arn))
    error_message = "El WAF debe ser de alcance CLOUDFRONT, en us-east-1; uno regional no se puede asociar a la distribución."
  }
}

variable "vpc_id" {
  type        = string
  description = "VPC del balanceador de la API, donde CloudFront crea su grupo de seguridad para llegar a él."
  nullable    = false
}

variable "balanceador_arn" {
  type        = string
  description = "Balanceador interno de la API, al que CloudFront llega como origen privado."
  nullable    = false
}

variable "dominio_api" {
  type        = string
  description = "Nombre del certificado del balanceador; CloudFront lo usa para verificarlo por TLS. No se publica en DNS."
  nullable    = false

  validation {
    condition     = endswith(var.dominio_api, ".puriy.andr2116d.online")
    error_message = "El dominio de la API debe estar dentro de puriy.andr2116d.online."
  }
}

variable "configuracion" {
  type = object({
    cognito = object({
      region            = string
      cliente_pasajeros = string
      cliente_personal  = string
    })
    tiempo_real = optional(object({
      host    = string
      dominio = string
    }))
    desafio = optional(object({
      url    = string
      origen = string
    }))
  })
  description = "Configuración pública que la web lee al arrancar desde config.json. Nunca lleva secretos: cualquiera puede leerla. El desafío es el SDK de WAF, que la web carga para resolverlo cuando compra sin cuenta."
  nullable    = false

  validation {
    condition     = alltrue([for desafio in var.configuracion.desafio[*] : startswith(desafio.url, "${desafio.origen}/") && can(regex("^https://[a-z0-9.-]+$", desafio.origen))])
    error_message = "El SDK del desafío debe ir por HTTPS y su dirección debe estar dentro de su origen."
  }
}

variable "retencion_versiones_dias" {
  type        = number
  description = "Días que se guarda una versión vieja de cada archivo de la web, para poder volver atrás."
  default     = 30
  nullable    = false

  validation {
    condition     = var.retencion_versiones_dias >= 1
    error_message = "Las versiones viejas deben guardarse al menos un día."
  }
}

variable "origenes_imagenes" {
  type        = list(string)
  description = "Orígenes además de la propia web desde donde se muestran imágenes, como el CloudFront de las fotos de los buses."
  default     = []
  nullable    = false

  validation {
    condition     = alltrue([for origen in var.origenes_imagenes : can(regex("^https://[a-z0-9.-]+$", origen))])
    error_message = "Cada origen de imágenes debe ser https:// con un nombre de servidor, sin ruta."
  }
}

variable "origenes_subida" {
  type        = list(string)
  description = "Orígenes además de la propia API a los que el navegador sube archivos con un enlace firmado, como el bucket de las fotos."
  default     = []
  nullable    = false

  validation {
    condition     = alltrue([for origen in var.origenes_subida : can(regex("^https://[a-z0-9.-]+$", origen))])
    error_message = "Cada origen de subida debe ser https:// con un nombre de servidor, sin ruta."
  }
}

variable "proteccion_borrado_habilitada" {
  type        = bool
  description = "Si Terraform se niega a borrar el bucket mientras tenga archivos. Sin protección, el entorno se puede destruir y volver a crear, como dev cada noche."
  nullable    = false
}
