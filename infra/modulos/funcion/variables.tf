variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: dev, qa o prod. En local las Lambdas corren en LocalStack con el mismo módulo."
  nullable    = false

  validation {
    condition     = contains(["local", "dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser local, dev, qa o prod."
  }
}

variable "nombre" {
  type        = string
  description = "Nombre corto de la Lambda, como redimensionar-foto; el nombre en AWS le agrega el proyecto y el entorno."
  nullable    = false

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{2,40}$", var.nombre))
    error_message = "El nombre debe ir en minúsculas, con guiones y sin espacios, entre 3 y 41 caracteres."
  }
}

variable "descripcion" {
  type        = string
  description = "Qué hace la Lambda, en una oración."
  nullable    = false
}

variable "codigo" {
  type = object({
    bucket = string
    clave  = string
  })
  description = "Zip con el binario bootstrap en el bucket de artefactos. El pipeline lo construye una vez y los tres entornos usan el mismo."
  nullable    = false

  validation {
    condition     = startswith(var.codigo.clave, "lambdas/") && endswith(var.codigo.clave, ".zip")
    error_message = "El código debe ser un zip dentro de la carpeta lambdas/ del bucket de artefactos."
  }
}

variable "permisos_json" {
  type        = string
  description = "Política con lo que hace la Lambda en AWS, con las acciones y los ARN exactos. Sin permisos propios, null."
  default     = null
}

variable "variables_entorno" {
  type        = map(string)
  description = "Variables de entorno de la Lambda. No van secretos: esos se leen de Secrets Manager."
  default     = {}
  nullable    = false
}

variable "memoria_mb" {
  type        = number
  description = "Memoria de la Lambda en MB; la CPU crece con ella."
  default     = 256
  nullable    = false

  validation {
    condition     = var.memoria_mb >= 128 && var.memoria_mb <= 10240
    error_message = "La memoria debe estar entre 128 y 10240 MB, lo que acepta Lambda."
  }
}

variable "tiempo_limite_segundos" {
  type        = number
  description = "Segundos que puede durar una invocación antes de que Lambda la corte."
  default     = 30
  nullable    = false

  validation {
    condition     = var.tiempo_limite_segundos >= 1 && var.tiempo_limite_segundos <= 900
    error_message = "El tiempo límite debe estar entre 1 y 900 segundos, el máximo de Lambda."
  }
}

variable "concurrencia_maxima" {
  type        = number
  description = "Invocaciones que pueden correr a la vez; con -1 no hay límite propio. Sirve para no ahogar a un servicio externo o a la base."
  default     = -1
  nullable    = false

  validation {
    condition     = var.concurrencia_maxima == -1 || var.concurrencia_maxima >= 1
    error_message = "La concurrencia debe ser -1 o al menos 1."
  }
}

variable "red" {
  type = object({
    vpc_id     = string
    subred_ids = list(string)
  })
  description = "VPC y subredes privadas, si la Lambda necesita llegar a la base. Es un objeto y no los ID sueltos porque Terraform debe saber desde el plan si hay red, aunque la VPC todavía no exista. Con red, la Lambda tiene su propio grupo de seguridad. Sin red, null."
  default     = null
}

variable "proxy_grupo_seguridad_id" {
  type        = string
  description = "Grupo de seguridad del RDS Proxy, el único lugar de la VPC al que llega la Lambda. Va aparte de la red porque el proxy también deja entrar al grupo de la Lambda. Sin red, null."
  default     = null

  validation {
    condition     = var.red == null || var.proxy_grupo_seguridad_id != null
    error_message = "Una Lambda en la VPC llega a la base por el proxy, así que necesita el grupo de seguridad del proxy."
  }
}

variable "retencion_logs_dias" {
  type        = number
  description = "Días que se guardan los logs de la Lambda."
  nullable    = false

  validation {
    condition     = contains([1, 3, 5, 7, 14, 30, 60, 90, 120, 150, 180, 365, 400, 545, 731, 1096, 1827, 2192, 2557, 2922, 3288, 3653], var.retencion_logs_dias)
    error_message = "La retención debe ser uno de los valores que acepta CloudWatch Logs."
  }
}

variable "invocadores" {
  type = map(object({
    servicio   = string
    origen_arn = string
  }))
  description = "Servicios que pueden llamar a la Lambda por su cuenta, como S3 al subir una foto o Cognito al confirmar una cuenta, cada uno solo desde su recurso. Una cola SQS no va aquí: la Lambda la lee con su propio rol."
  default     = {}
  nullable    = false

  validation {
    condition     = alltrue([for invocador in values(var.invocadores) : endswith(invocador.servicio, ".amazonaws.com") && startswith(invocador.origen_arn, "arn:aws:")])
    error_message = "Cada invocador debe ser un servicio de AWS (como s3.amazonaws.com) con el ARN exacto de su recurso."
  }
}

variable "cola" {
  type = object({
    arn  = string
    lote = optional(number, 10)
  })
  description = "Cola SQS que dispara la Lambda, si la hay. La Lambda devuelve solo los mensajes que fallaron, y la cola repite esos. lote es cuántos mensajes recibe por invocación."
  default     = null

  validation {
    condition     = var.cola == null || (startswith(try(var.cola.arn, ""), "arn:aws:sqs:") && try(var.cola.lote >= 1 && var.cola.lote <= 10, false))
    error_message = "La cola debe ser el ARN de una cola SQS, con lotes de 1 a 10 mensajes, el máximo de una cola FIFO."
  }
}

variable "base_datos" {
  type = object({
    host        = string
    resource_id = string
    nombre      = optional(string, "puriy")
    usuario     = optional(string, "puriy_api")
    contrasena  = optional(string, "")
  })
  description = "Dónde entra la Lambda a PostgreSQL. En AWS es el RDS Proxy, con su ID para el permiso de IAM, y se entra con un token sin contraseña. En local es el contenedor, con la contraseña de prueba y sin TLS. Sin base, null."
  default     = null
}
