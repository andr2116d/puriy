# Con el provider simulado, apply no crea nada en AWS: solo inventa los ID para poder compararlos.
mock_provider "aws" {
  # El simulador inventa texto al azar como JSON de las políticas; el provider exige un JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  # El provider revisa que estos atributos sean ARN de verdad.
  mock_data "aws_caller_identity" {
    defaults = {
      account_id = "123456789012"
    }
  }

  mock_resource "aws_kms_key" {
    defaults = {
      arn = "arn:aws:kms:sa-east-1:123456789012:key/00000000-0000-0000-0000-000000000000"
    }
  }

  mock_resource "aws_sns_topic" {
    defaults = {
      arn = "arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-ventas.fifo"
    }
  }

  mock_resource "aws_sqs_queue" {
    defaults = {
      arn = "arn:aws:sqs:sa-east-1:123456789012:puriy-project-dev-generar-boleto.fifo"
      url = "https://sqs.sa-east-1.amazonaws.com/123456789012/puriy-project-dev-generar-boleto.fifo"
    }
  }
}

variables {
  proyecto = "puriy-project"
  entorno  = "dev"
  tema     = "ventas"
  colas = {
    generar-boleto = {
      tipos_evento = ["VentaConfirmada", "VentaPostergada"]
    }
    emitir-comprobante = {
      intentos_maximos = 5
    }
  }
}

run "el_tema_es_fifo_y_cifrado" {
  command = apply

  assert {
    condition     = aws_sns_topic.this.name == "puriy-project-dev-ventas.fifo" && aws_sns_topic.this.fifo_topic
    error_message = "El tema debe ser FIFO, para que los eventos de una misma compra lleguen en orden."
  }

  assert {
    condition     = !aws_sns_topic.this.content_based_deduplication
    error_message = "El tema no debe deduplicar por contenido: el outbox manda el ID del evento, así dos eventos iguales en contenido no se pierden."
  }

  assert {
    condition     = aws_sns_topic.this.kms_master_key_id == aws_kms_key.this.arn && aws_kms_key.this.enable_key_rotation
    error_message = "El tema debe guardar los eventos cifrados con su propia llave, que rota sola."
  }

  assert {
    condition = anytrue([
      for declaracion in data.aws_iam_policy_document.llave.statement :
      anytrue([for principal in declaracion.principals : principal.identifiers == toset(["sns.amazonaws.com"])])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:SourceAccount" && condicion.values == tolist(["123456789012"])])
    ])
    error_message = "Solo SNS de esta cuenta debe poder usar la llave para entregar los eventos."
  }

  assert {
    condition     = output.llave_arn == aws_kms_key.this.arn
    error_message = "La salida debe dar la llave, para darle a cada publicador el permiso de cifrar con ella."
  }
}

run "cada_consumidor_tiene_su_cola_fifo_con_cola_de_errores" {
  command = apply

  assert {
    condition     = toset(keys(aws_sqs_queue.cola)) == toset(["generar-boleto", "emitir-comprobante"]) && alltrue([for cola in aws_sqs_queue.cola : cola.fifo_queue && cola.sqs_managed_sse_enabled])
    error_message = "Cada consumidor debe tener su propia cola FIFO cifrada."
  }

  assert {
    condition     = aws_sqs_queue.cola["generar-boleto"].name == "puriy-project-dev-generar-boleto.fifo" && aws_sqs_queue.errores["generar-boleto"].name == "puriy-project-dev-generar-boleto-errores.fifo"
    error_message = "Las colas deben llevar el nombre de su entorno y su consumidor."
  }

  assert {
    condition = alltrue([
      for nombre, cola in aws_sqs_queue.cola :
      jsondecode(cola.redrive_policy).deadLetterTargetArn == aws_sqs_queue.errores[nombre].arn && jsondecode(cola.redrive_policy).maxReceiveCount == 5
    ])
    error_message = "Un mensaje que falla cinco veces debe pasar a la cola de errores de su consumidor."
  }

  assert {
    condition     = alltrue([for cola in aws_sqs_queue.errores : cola.message_retention_seconds == 1209600 && cola.fifo_queue])
    error_message = "La cola de errores debe guardar los mensajes 14 días para revisarlos o volver a procesarlos."
  }

  assert {
    condition     = alltrue([for cola in aws_sqs_queue.cola : cola.deduplication_scope == "messageGroup" && cola.fifo_throughput_limit == "perMessageGroupId"])
    error_message = "Las colas deben escalar por grupo de mensajes, así una compra no frena a las demás."
  }
}

run "un_mensaje_en_la_cola_de_errores_dispara_una_alarma" {
  command = apply

  variables {
    acciones_alarma = ["arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-alertas"]
  }

  assert {
    condition     = length(aws_cloudwatch_metric_alarm.errores) == length(var.colas)
    error_message = "Cada cola de errores debe tener su alarma."
  }

  assert {
    condition = alltrue([
      for nombre, alarma in aws_cloudwatch_metric_alarm.errores :
      alarma.namespace == "AWS/SQS" && alarma.metric_name == "ApproximateNumberOfMessagesVisible" &&
      alarma.comparison_operator == "GreaterThanThreshold" && alarma.threshold == 0 &&
      alarma.dimensions["QueueName"] == aws_sqs_queue.errores[nombre].name
    ])
    error_message = "La alarma debe sonar con el primer mensaje que llegue a la cola de errores."
  }

  assert {
    condition = alltrue([
      for alarma in aws_cloudwatch_metric_alarm.errores :
      alarma.alarm_actions == toset(var.acciones_alarma) && alarma.treat_missing_data == "notBreaching"
    ])
    error_message = "La alarma debe avisar a quien se pide, y no sonar cuando la cola no informa nada."
  }

  assert {
    condition = alltrue([
      for nombre, alarma in aws_cloudwatch_metric_alarm.errores : alarma.alarm_name == "puriy-project-dev-ventas-${nombre}-errores"
    ])
    error_message = "La alarma debe llevar el tema en su nombre: sin él se llama igual que la de errores de la Lambda que lee la cola, que pone observacion, y una pisa a la otra en cada despliegue."
  }
}

run "solo_su_tema_escribe_en_las_colas" {
  command = apply

  assert {
    condition = alltrue([
      for declaracion in data.aws_iam_policy_document.cola["generar-boleto"].statement :
      declaracion.actions == toset(["sqs:SendMessage"])
      && anytrue([for principal in declaracion.principals : principal.identifiers == toset(["sns.amazonaws.com"])])
      && anytrue([for condicion in declaracion.condition : condicion.variable == "aws:SourceArn" && condicion.values == tolist([aws_sns_topic.this.arn])])
    ])
    error_message = "Solo el tema de este módulo debe poder escribir en sus colas."
  }

  assert {
    condition     = alltrue([for suscripcion in aws_sns_topic_subscription.cola : suscripcion.protocol == "sqs" && suscripcion.raw_message_delivery])
    error_message = "Las colas deben recibir el evento tal cual, sin el sobre de SNS."
  }
}

run "cada_consumidor_recibe_solo_sus_tipos_de_evento" {
  command = apply

  assert {
    condition     = jsondecode(aws_sns_topic_subscription.cola["generar-boleto"].filter_policy) == { tipo = ["VentaConfirmada", "VentaPostergada"] }
    error_message = "Una cola con tipos de evento debe recibir solo esos tipos."
  }

  assert {
    condition     = aws_sns_topic_subscription.cola["emitir-comprobante"].filter_policy == null || aws_sns_topic_subscription.cola["emitir-comprobante"].filter_policy == ""
    error_message = "Una cola sin tipos de evento debe recibir todos los del tema."
  }
}

run "entrega_el_tema_y_las_colas" {
  command = apply

  assert {
    condition     = output.tema_arn == aws_sns_topic.this.arn && output.colas["generar-boleto"].arn == aws_sqs_queue.cola["generar-boleto"].arn
    error_message = "Las salidas deben dar el tema, para publicar, y cada cola, para que su Lambda la lea."
  }
}

run "un_tema_sin_consumidores_solo_crea_el_tema" {
  command = apply

  variables {
    colas = {}
  }

  assert {
    condition     = length(aws_sqs_queue.cola) == 0 && length(aws_sns_topic_subscription.cola) == 0
    error_message = "Sin consumidores no debe haber colas que pagar."
  }
}

run "rechaza_un_tema_con_mayusculas" {
  command = plan

  variables {
    tema = "Ventas"
  }

  expect_failures = [var.tema]
}

run "rechaza_una_cola_sin_reintentos" {
  command = plan

  variables {
    colas = {
      generar-boleto = {
        intentos_maximos = 0
      }
    }
  }

  expect_failures = [var.colas]
}
