mock_provider "aws" {
  # El simulador inventa texto al azar; el provider exige que una política sea JSON válido.
  mock_data "aws_iam_policy_document" {
    defaults = {
      json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}"
    }
  }

  # El provider revisa que la cuenta tenga 12 dígitos, como la que limita quién invoca una Lambda.
  mock_data "aws_caller_identity" {
    defaults = {
      account_id = "123456789012"
    }
  }

  # ElastiCache exige una contraseña de 16 a 128 caracteres, y el simulador inventa una más corta.
  mock_ephemeral "aws_secretsmanager_random_password" {
    defaults = {
      random_password = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
    }
  }
}

variables {
  cuenta_id        = "123456789012"
  etiqueta_backend = "0000000000000000000000000000000000000000"
}

# Con el provider simulado, lo que AWS calcula al crear queda sin conocer en el plan, igual que en un
# entorno que se despliega por primera vez.
run "el_entorno_se_planea_desde_cero" {
  command = plan
}

run "la_operacion_se_vigila_desde_el_entorno" {
  command = plan

  assert {
    condition     = module.observacion.tablero_nombre == "puriy-project-prod-operacion"
    error_message = "El entorno debe conectar el módulo observacion con su propio nombre de entorno."
  }
}

run "el_cierre_del_embarque_se_programa_desde_el_entorno" {
  command = plan

  assert {
    condition     = module.embarque.horario_name == "puriy-project-prod-cerrar-embarques"
    error_message = "El entorno debe conectar el módulo embarque con su propio nombre de entorno."
  }

  assert {
    condition     = module.generar_manifiesto.lambda_function_name == "puriy-project-prod-generar-manifiesto"
    error_message = "El entorno debe declarar la función generar-manifiesto con su propio nombre de entorno."
  }
}

run "la_lambda_emitir_comprobante_se_vigila_desde_el_entorno" {
  command = plan

  assert {
    condition     = contains(module.observacion.funciones_vigiladas, "emitir-comprobante")
    error_message = "El entorno debe vigilar la Lambda emitir-comprobante: sin sus alarmas, una venta sin comprobante pasaría sin aviso."
  }
}

run "la_lambda_generar_boleto_se_vigila_desde_el_entorno" {
  command = plan

  assert {
    condition     = contains(module.observacion.funciones_vigiladas, "generar-boleto")
    error_message = "El entorno debe vigilar la Lambda generar-boleto: sin sus alarmas, un pasajero sin boleto pasaría sin aviso."
  }
}

run "la_lambda_publicar_asientos_se_vigila_desde_el_entorno" {
  command = plan

  assert {
    condition     = contains(module.observacion.funciones_vigiladas, "publicar-asientos")
    error_message = "El entorno debe vigilar la Lambda publicar-asientos: si falla, el mapa de asientos deja de enterarse de lo que se aparta o se libera."
  }
}

run "la_lambda_generar_manifiesto_se_vigila_desde_el_entorno" {
  command = plan

  assert {
    condition     = contains(module.observacion.funciones_vigiladas, "generar-manifiesto")
    error_message = "El entorno debe vigilar la Lambda generar-manifiesto: si falla, el embarque de una salida no se cierra y nadie se entera."
  }
}

run "las_cuentas_de_pasajeros_se_confirman_desde_el_entorno" {
  command = plan

  assert {
    condition     = module.correo.remitente == "no-reply@puriy.andr2116d.online"
    error_message = "Los correos deben salir del dominio del entorno."
  }

  assert {
    condition     = module.confirmar_cuenta.lambda_function_name == "puriy-project-prod-confirmar-cuenta"
    error_message = "El entorno debe declarar el disparador confirmar-cuenta con su propio nombre de entorno."
  }
}
