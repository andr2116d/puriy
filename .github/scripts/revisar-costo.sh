#!/usr/bin/env bash
set -euo pipefail

# Uso: revisar-costo.sh <costo-anterior.json> <costo-nuevo.json> <proyecto> <límite en dólares>
# Sale con 1 si el aumento supera el límite y con 2 si Infracost no pudo leer el proyecto.
proyecto=$3
limite=$4

costo_mensual() {
  if [[ ! -s "$1" ]]; then
    echo 0
    return
  fi
  # Si Infracost no puede leer un módulo, el costo sale en cero y el aumento pasaría sin aprobación.
  if jq -e --arg p "$proyecto" '[.projects[] | select(.project_name == $p) | .diagnostics[]? | select(.severity == "critical")] | length > 0' "$1" > /dev/null; then
    echo "Infracost no pudo leer el proyecto $proyecto:" >&2
    jq -r --arg p "$proyecto" '.projects[] | select(.project_name == $p) | .diagnostics[]? | select(.severity == "critical") | "- \(.prefix): \(.message)"' "$1" >&2
    return 2
  fi
  jq --arg p "$proyecto" '[.projects[] | select(.project_name == $p) | .resources[]? | .cost_components[]? | .total_monthly_cost | tonumber] | add // 0' "$1"
}

if ! jq -e --arg p "$proyecto" 'any(.projects[]; .project_name == $p)' "$2" > /dev/null; then
  echo "El proyecto $proyecto no aparece en el costo nuevo." >&2
  exit 2
fi

anterior=$(costo_mensual "$1")
nuevo=$(costo_mensual "$2")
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
