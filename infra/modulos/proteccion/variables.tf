variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: local, dev, qa o prod."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "limite_api_por_ip" {
  type        = number
  description = "Pedidos a /api que una misma IP puede hacer cada 5 minutos antes de quedar bloqueada hasta que baje de ese número."
  default     = 2000
  nullable    = false

  validation {
    condition     = var.limite_api_por_ip >= 10 && floor(var.limite_api_por_ip) == var.limite_api_por_ip
    error_message = "El límite debe ser un número entero de al menos 10, el mínimo que acepta WAF."
  }
}

variable "limite_compras_sin_cuenta_por_ip" {
  type        = number
  description = "Pedidos de compra sin sesión que una misma IP puede hacer cada 5 minutos antes de tener que resolver un desafío. Es mucho menor que el límite de la API, porque una persona real aparta pocos asientos."
  default     = 100
  nullable    = false

  validation {
    condition     = var.limite_compras_sin_cuenta_por_ip >= 10 && floor(var.limite_compras_sin_cuenta_por_ip) == var.limite_compras_sin_cuenta_por_ip
    error_message = "El límite del desafío debe ser un número entero de al menos 10, el mínimo que acepta WAF."
  }
}

variable "limite_regional_por_ip" {
  type        = number
  description = "Pedidos que una misma IP puede hacer cada 5 minutos a las APIs de la región antes de quedar bloqueada. La pasarela manda sus avisos desde pocas IP, por eso el límite deja pasar un feriado entero."
  default     = 2000
  nullable    = false

  validation {
    condition     = var.limite_regional_por_ip >= 10 && floor(var.limite_regional_por_ip) == var.limite_regional_por_ip
    error_message = "El límite debe ser un número entero de al menos 10, el mínimo que acepta WAF."
  }
}

variable "retencion_logs_dias" {
  type        = number
  description = "Días que se guardan los pedidos que revisa el WAF."
  nullable    = false

  validation {
    condition     = contains([1, 3, 5, 7, 14, 30, 60, 90, 120, 150, 180, 365, 400, 545, 731, 1096, 1827, 2192, 2557, 2922, 3288, 3653], var.retencion_logs_dias)
    error_message = "La retención debe ser uno de los valores que acepta CloudWatch, por ejemplo 30, 90 o 365 días."
  }
}

variable "limite_registros_por_ip" {
  type        = number
  description = "Pedidos para crear o confirmar una cuenta que una misma IP puede hacer cada 10 minutos antes de recibir 429."
  default     = 10
  nullable    = false

  validation {
    condition     = var.limite_registros_por_ip >= 10 && floor(var.limite_registros_por_ip) == var.limite_registros_por_ip
    error_message = "El límite debe ser un número entero de al menos 10, el mínimo que acepta WAF."
  }
}
