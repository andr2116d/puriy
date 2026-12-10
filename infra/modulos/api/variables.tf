variable "proyecto" {
  type        = string
  description = "Prefijo de los nombres en AWS."
  nullable    = false
}

variable "entorno" {
  type        = string
  description = "Entorno donde se despliega: dev, qa o prod. En local la API corre en Docker Compose con la misma imagen, por eso no está en la lista."
  nullable    = false

  validation {
    condition     = contains(["dev", "qa", "prod"], var.entorno)
    error_message = "El entorno debe ser dev, qa o prod."
  }
}

variable "vpc_id" {
  type        = string
  description = "VPC donde corre la API."
  nullable    = false
}

variable "subred_ids" {
  type        = list(string)
  description = "Subredes privadas donde quedan el balanceador y las tareas, sin IP pública."
  nullable    = false

  validation {
    condition     = length(var.subred_ids) >= 2
    error_message = "La API necesita subredes en al menos dos zonas, porque el balanceador no acepta menos."
  }
}

variable "dominio" {
  type        = string
  description = "Nombre con el que CloudFront llama al balanceador. No se publica: solo sirve para que el certificado coincida."
  nullable    = false

  validation {
    condition     = endswith(var.dominio, ".puriy.andr2116d.online")
    error_message = "El dominio debe estar dentro de puriy.andr2116d.online, la zona donde se valida el certificado."
  }
}

variable "zona_id" {
  type        = string
  description = "Zona de Route 53 de Puriy, donde se valida el certificado del balanceador."
  nullable    = false
}

variable "grupos_permitidos_ids" {
  type        = map(string)
  description = "Grupos de seguridad que pueden llegar al balanceador, como el de CloudFront, cada uno con un nombre fijo. El nombre va como llave porque el ID recién se conoce al crear el grupo, y Terraform necesita las llaves desde el plan. Mientras no haya ninguno, nadie entra."
  default     = {}
  nullable    = false

  validation {
    condition     = alltrue([for nombre in keys(var.grupos_permitidos_ids) : can(regex("^[a-z][a-z0-9-]*$", nombre))])
    error_message = "El nombre de cada grupo permitido debe ir en minúsculas, con letras, números o guiones."
  }

  validation {
    condition     = length(distinct(values(var.grupos_permitidos_ids))) == length(var.grupos_permitidos_ids)
    error_message = "Un mismo grupo de seguridad no puede aparecer con dos nombres."
  }
}

variable "proteccion_borrado_habilitada" {
  type        = bool
  description = "Si AWS impide borrar el balanceador. Se activa en prod, porque sin él la API queda fuera de servicio."
  nullable    = false
}

variable "vpc_cidr_block" {
  type        = string
  description = "Rango de la VPC. Las tareas solo salen por HTTPS hacia él, donde están los endpoints privados de AWS."
  nullable    = false
}

variable "imagen" {
  type        = string
  description = "Imagen de la API con su etiqueta, como repositorio:etiqueta. La etiqueta sale del contenido del backend, así la misma imagen pasa de dev a qa y prod."
  nullable    = false

  validation {
    condition     = can(regex("^[^:]+:[A-Za-z0-9_.-]+$", var.imagen)) && !endswith(var.imagen, ":latest")
    error_message = "La imagen debe llevar una etiqueta fija; latest cambia con cada imagen y no dice qué versión corre."
  }
}

variable "repositorio_imagen_arn" {
  type        = string
  description = "Repositorio de ECR de la imagen, el único del que el rol de ejecución puede bajar."
  nullable    = false
}

variable "variables_entorno" {
  type        = map(string)
  description = "Variables de entorno del contenedor, como los emisores de Cognito. No van secretos: esos se leen de Secrets Manager."
  default     = {}
  nullable    = false
}

variable "cpu" {
  type        = number
  description = "CPU de cada tarea en unidades de Fargate: 256 es un cuarto de vCPU."
  nullable    = false

  validation {
    condition     = contains([256, 512, 1024, 2048, 4096], var.cpu)
    error_message = "La CPU debe ser 256, 512, 1024, 2048 o 4096, los tamaños que ofrece Fargate."
  }
}

variable "memoria_mb" {
  type        = number
  description = "Memoria de cada tarea en MB. Fargate solo acepta ciertos valores según la CPU."
  nullable    = false

  validation {
    condition = (
      contains([256, 512, 1024, 2048, 4096], var.cpu)
      && var.memoria_mb >= { 256 = 512, 512 = 1024, 1024 = 2048, 2048 = 4096, 4096 = 8192 }[tostring(var.cpu)]
      && var.memoria_mb <= { 256 = 2048, 512 = 4096, 1024 = 8192, 2048 = 16384, 4096 = 30720 }[tostring(var.cpu)]
      && (var.memoria_mb == 512 || var.memoria_mb % 1024 == 0)
    )
    error_message = "La memoria no va con esa CPU: con 256 va de 512 a 2048 MB, con 512 de 1024 a 4096, con 1024 de 2048 a 8192, con 2048 de 4096 a 16384 y con 4096 de 8192 a 30720, en saltos de 1024."
  }
}

variable "tareas" {
  type        = number
  description = "Cantidad de tareas que corren a la vez. Con dos o más, ECS las reparte entre las zonas."
  nullable    = false

  validation {
    condition     = var.tareas >= 1 && floor(var.tareas) == var.tareas
    error_message = "Debe correr al menos una tarea."
  }
}

variable "tareas_maximas" {
  type        = number
  description = "Hasta cuántas tareas puede sumar el autoescalado cuando sube la CPU, como en un feriado. Sin valor, el servicio corre siempre la cantidad de tareas."
  default     = null

  validation {
    condition     = var.tareas_maximas == null || (try(var.tareas_maximas >= var.tareas, false) && try(floor(var.tareas_maximas) == var.tareas_maximas, false))
    error_message = "El máximo de tareas debe ser un número entero y no puede ser menor que las tareas del entorno."
  }
}

variable "retencion_logs_dias" {
  type        = number
  description = "Días que se guardan los logs de la API."
  nullable    = false

  validation {
    condition     = contains([1, 3, 5, 7, 14, 30, 60, 90, 120, 150, 180, 365, 400, 545, 731, 1096, 1827, 2192, 2557, 2922, 3288, 3653], var.retencion_logs_dias)
    error_message = "La retención debe ser uno de los valores que acepta CloudWatch Logs."
  }
}

variable "spot_habilitado" {
  type        = bool
  description = "Si las tareas corren en Fargate Spot, que cuesta cerca de 70 % menos aunque AWS puede cortarlas con dos minutos de aviso. Sirve para dev y qa; prod corre en Fargate normal."
  nullable    = false
}

variable "salida_internet_habilitada" {
  type        = bool
  description = "Si las tareas pueden salir por HTTPS a internet a través del NAT de la red, para bajar las llaves de Cognito y llamar a la pasarela de pago. El filtro de DNS de la red sigue limitando a qué dominios llegan."
  nullable    = false
}

variable "base_datos" {
  type = object({
    host                      = string
    puerto                    = number
    nombre                    = string
    resource_id               = string
    grupo_seguridad_id        = string
    secreto_administrador_arn = string
    llave_arn                 = string
  })
  description = "Base de la API: dónde está, su grupo de seguridad, su ID interno para el permiso de IAM, y el secreto y la llave del administrador, que solo usan las migraciones."
  nullable    = false
}

variable "cache" {
  type = object({
    direccion          = string
    puerto             = number
    secreto_arn        = string
    llave_arn          = string
    grupo_seguridad_id = string
  })
  description = "Valkey donde la API guarda las búsquedas unos segundos: dónde está, su grupo de seguridad, y el secreto y la llave de su contraseña. Sin caché, la API busca directo en la base."
  default     = null
}

variable "temas_eventos" {
  type = map(object({
    tema_arn  = string
    llave_arn = string
  }))
  description = "Tema SNS FIFO y llave de cada clase de evento, como ventas o salidas, donde el trabajador publica los eventos que guarda el núcleo. Mientras no haya ninguno, el trabajador no puede publicar en ningún lado."
  default     = {}
  nullable    = false

  validation {
    condition     = alltrue([for tema in values(var.temas_eventos) : can(regex("^arn:aws:sns:[a-z0-9-]+:[0-9]{12}:[a-zA-Z0-9_-]+\\.fifo$", tema.tema_arn))])
    error_message = "Cada tema debe ser el ARN de un tema SNS FIFO, que termina en .fifo."
  }
}
