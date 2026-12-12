# IAM deja hasta 20 políticas administradas por rol. Las lecturas de cada capacidad se juntan en
# pocas políticas, así queda lugar para la escritura de las que el equipo agregue.
locals {
  lecturas = {
    base = {
      contenido = "la red, la base, las cuentas y el WAF"
      documentos = [
        data.aws_iam_policy_document.lectura_red.json,
        data.aws_iam_policy_document.lectura_base_datos.json,
        data.aws_iam_policy_document.lectura_identidad.json,
        data.aws_iam_policy_document.lectura_proteccion.json,
      ]
    }
    aplicacion = {
      contenido = "la API, la web, las funciones y la mensajería"
      documentos = [
        data.aws_iam_policy_document.lectura_api.json,
        data.aws_iam_policy_document.lectura_frontend.json,
        data.aws_iam_policy_document.lectura_funciones.json,
        data.aws_iam_policy_document.lectura_conexiones.json,
        data.aws_iam_policy_document.lectura_mensajeria.json,
      ]
    }
    servicios = {
      contenido = "los buckets, los secretos y los servicios que suman las historias"
      documentos = [
        data.aws_iam_policy_document.lectura_almacenamiento.json,
        data.aws_iam_policy_document.lectura_cache.json,
        data.aws_iam_policy_document.lectura_apis.json,
        data.aws_iam_policy_document.lectura_tiempo_real.json,
        data.aws_iam_policy_document.lectura_operacion.json,
        data.aws_iam_policy_document.lectura_correo.json,
      ]
    }
  }

  # Cambiar la descripción de una política obliga a recrearla; por eso cada grupo dice qué junta en
  # términos que no cambian al sumar una lectura.

  # Una política administrada no puede pasar de 6144 caracteres sin contar los espacios.
  maximo_caracteres_politica = 6144

  lecturas_por_despliegue = {
    for par in setproduct(keys(local.ramas_por_entorno), keys(local.lecturas)) :
    "${par[0]}-${par[1]}" => { entorno = par[0], grupo = par[1] }
  }
}

data "aws_iam_policy_document" "lectura" {
  for_each = local.lecturas

  source_policy_documents = each.value.documentos
}

resource "aws_iam_policy" "lectura" {
  for_each = local.lecturas

  name        = "${local.proyecto}-github-leer-${each.key}"
  description = "Lectura de ${each.value.contenido} de todos los entornos, para el plan y para refrescar antes de desplegar."
  policy      = data.aws_iam_policy_document.lectura[each.key].minified_json

  tags = {
    Name = "${local.proyecto}-github-leer-${each.key}"
  }

  lifecycle {
    precondition {
      condition     = length(data.aws_iam_policy_document.lectura[each.key].minified_json) <= local.maximo_caracteres_politica
      error_message = "La lectura ${each.key} pasa de 6144 caracteres; una parte debe ir a otro grupo."
    }
  }
}

resource "aws_iam_role_policy_attachment" "plan_lectura" {
  for_each = aws_iam_policy.lectura

  role       = aws_iam_role.plan.name
  policy_arn = each.value.arn
}

resource "aws_iam_role_policy_attachment" "despliegue_lectura" {
  for_each = local.lecturas_por_despliegue

  role       = aws_iam_role.despliegue[each.value.entorno].name
  policy_arn = aws_iam_policy.lectura[each.value.grupo].arn
}
