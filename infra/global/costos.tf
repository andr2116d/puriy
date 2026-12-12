# Los default_tags de cada entorno ponen Proyecto y Entorno en todo lo que crean, pero Facturación
# solo agrupa el gasto por una etiqueta activa. Con estas dos, Cost Explorer separa lo que cuesta
# Puriy de los otros proyectos de la cuenta, y dev, qa y prod entre sí.
resource "aws_ce_cost_allocation_tag" "this" {
  for_each = toset(["Proyecto", "Entorno"])

  tag_key = each.value
  status  = "Active"
}
