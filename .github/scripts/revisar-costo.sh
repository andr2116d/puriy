#!/usr/bin/env bash
set -euo pipefail

costo_mensual() {
  if [[ -s "$1" ]]; then
    jq '.summary.total_monthly_cost // "0" | tonumber' "$1"
  else
    echo 0
  fi
}

anterior=$(costo_mensual "$1")
nuevo=$(costo_mensual "$2")
limite=$3
aumento=$(jq -n "$nuevo - $anterior")

jq -n -r --argjson anterior "$anterior" --argjson nuevo "$nuevo" --argjson aumento "$aumento" --argjson limite "$limite" '
  def dolares: (. * 100 | round / 100 | tostring) + " USD";
  "### Costo mensual estimado",
  "",
  "| Antes | Después | Cambio | Límite sin aprobación |",
  "|---|---|---|---|",
  "| \($anterior | dolares) | \($nuevo | dolares) | \($aumento | dolares) | \($limite | dolares) |",
  "",
  if $aumento > $limite then
    "El aumento supera el límite, así que el despliegue espera la aprobación del dueño del repo."
  else
    "El aumento está dentro del límite."
  end
'

jq -n -e --argjson aumento "$aumento" --argjson limite "$limite" '$aumento <= $limite' > /dev/null
