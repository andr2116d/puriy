variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod. En local la API, la cola y el horario viven en LocalStack."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "funcion_conciliar_arn" {
  type        = string
  description = "Lambda conciliar-pagos, que el horario invoca cada 5 minutos."
  nullable    = false

  validation {
    condition     = startswith(var.funcion_conciliar_arn, "arn:aws:lambda:")
    error_message = "La función debe ser el ARN de una Lambda."
  }
}

variable "waf" {
  type = object({
    web_acl_arn = string
  })
  description = "WAF regional que protege la API. Es un objeto y no el ARN suelto porque Terraform debe saber desde el plan si hay WAF, aunque todavía no exista. En local, null."
  default     = null
}

variable "red" {
  type = object({
    vpc_id = string
  })
  description = "VPC donde corren las Lambdas que atienden los avisos y concilian. Es un objeto por la misma razón que el WAF. En local, null, y las Lambdas no tienen grupo de seguridad."
  default     = null
}

variable "proxy_grupo_seguridad_id" {
  type        = string
  description = "Grupo de seguridad del RDS Proxy, el único lugar de la VPC al que llegan las Lambdas. Va aparte de la red porque el proxy también deja entrar al grupo de las Lambdas. En local, null."
  default     = null
}

variable "avisos_por_segundo" {
  type        = number
  description = "Avisos por segundo que la API acepta en promedio; una ráfaga puede llegar al doble. Pasado eso responde 429 y la pasarela vuelve a mandar el aviso más tarde."
  default     = 50
  nullable    = false

  validation {
    condition     = var.avisos_por_segundo >= 1 && floor(var.avisos_por_segundo) == var.avisos_por_segundo
    error_message = "El límite debe ser un número entero de al menos 1 aviso por segundo."
  }
}

variable "retencion_logs_dias" {
  type        = number
  description = "Días que se guardan los logs de acceso de la API."
  nullable    = false

  validation {
    condition     = contains([1, 3, 5, 7, 14, 30, 60, 90, 120, 150, 180, 365, 400, 545, 731, 1096, 1827, 2192, 2557, 2922, 3288, 3653], var.retencion_logs_dias)
    error_message = "La retención debe ser uno de los valores que acepta CloudWatch Logs."
  }
}
