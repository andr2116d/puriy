# Los planes de respaldo llevan un ID que inventa AWS y no aceptan condiciones por etiqueta, así que
# si los creara el pipeline de cada entorno, el rol de dev podría borrar los de prod. Por eso viven
# en global, que solo se aplica a mano, y cada plan elige la base de su entorno por la etiqueta.
# Dev hace lo mismo que prod con menos días, así cada noche prueba también la copia a us-east-1. Qa
# no tiene plan: se arma para las pruebas de estrés y se puede rehacer.
locals {
  respaldos = {
    dev = {
      retencion_diaria_dias         = 7
      retencion_semanal_dias        = 0
      region_copia                  = "us-east-1"
      proteccion_borrado_habilitada = false
    }
    prod = {
      retencion_diaria_dias         = 35
      retencion_semanal_dias        = 185
      region_copia                  = "us-east-1"
      proteccion_borrado_habilitada = true
    }
  }
}

module "respaldo" {
  source   = "../modulos/respaldo"
  for_each = local.respaldos

  proyecto                      = local.proyecto
  entorno                       = each.key
  retencion_diaria_dias         = each.value.retencion_diaria_dias
  retencion_semanal_dias        = each.value.retencion_semanal_dias
  region_copia                  = each.value.region_copia
  proteccion_borrado_habilitada = each.value.proteccion_borrado_habilitada
}
