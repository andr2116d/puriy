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

variable "balanceador_arn" {
  type        = string
  description = "Balanceador de la API, del que se vigilan los errores 5xx y el tiempo de respuesta."
  nullable    = false

  validation {
    condition     = can(regex("^arn:aws:elasticloadbalancing:[a-z0-9-]+:[0-9]{12}:loadbalancer/app/.+$", var.balanceador_arn))
    error_message = "El balanceador debe ser el ARN de un balanceador de aplicaciones."
  }
}

variable "ecs_cluster_name" {
  type        = string
  description = "Clúster de ECS donde corren la API y el trabajador del núcleo."
  nullable    = false
}

variable "ecs_service_name" {
  type        = string
  description = "Servicio de ECS de la API."
  nullable    = false
}

variable "ecs_service_trabajador_name" {
  type        = string
  description = "Servicio de ECS del trabajador del núcleo."
  nullable    = false
}

variable "grupo_logs_api_name" {
  type        = string
  description = "Grupo de logs de CloudWatch de la API, donde se cuentan los pagos que quedan en revisión, las ventas fallidas y cuánto tarda el panel del pasajero."
  nullable    = false
}

variable "cola_comprobantes_arn" {
  type        = string
  description = "Cola donde llegan las ventas y las anulaciones que emiten su comprobante. Si su mensaje más viejo espera demasiado, algo no se está procesando."
  nullable    = false

  validation {
    condition     = can(regex("^arn:aws:sqs:[a-z0-9-]+:[0-9]{12}:.+$", var.cola_comprobantes_arn))
    error_message = "La cola de comprobantes debe ser el ARN de una cola de SQS."
  }
}

variable "funciones" {
  type = map(object({
    lambda_function_name = string
    cola_errores_arn     = string
  }))
  description = "Lambdas que se vigilan, con la clave corta de cada una (como redimensionar-foto), su nombre en AWS y su cola de errores, tal como las entrega el módulo funcion."
  default     = {}
  nullable    = false

  validation {
    condition     = alltrue([for clave, funcion in var.funciones : can(regex("^[a-z][a-z0-9-]{2,40}$", clave)) && can(regex("^arn:aws:sqs:[a-z0-9-]+:[0-9]{12}:.+$", funcion.cola_errores_arn))])
    error_message = "Cada función debe tener una clave en minúsculas con guiones y el ARN de su cola de errores."
  }
}
variable "conciliacion" {
  type = object({
    grupo_logs_name         = string
    cola_errores_avisos_arn = string
  })
  description = "Grupo de logs de la Lambda que concilia los pagos en revisión, donde registra cuántos siguen sin resolver pasado el plazo, y cola de errores de los avisos de la pasarela. Sin conciliación, null."
  default     = null
}
