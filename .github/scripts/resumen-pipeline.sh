#!/usr/bin/env bash
set -euo pipefail

# Uso: GH_REPO=dueño/repo SHA=<commit> resumen-pipeline.sh > resumen.md
# Arma la tabla de los pasos del pipeline de un commit, en el orden en que conviene leerlos, con el
# último intento de cada paso: un paso que se volvió a correr muestra cómo terminó, no el cancelado.
checks=$(gh api "repos/$GH_REPO/commits/$SHA/check-runs" --paginate \
  --jq '.check_runs[] | select(.app.slug == "github-actions") | [.name, (.conclusion // .status), .started_at, (.completed_at // ""), .html_url] | @tsv')

pasos=(
  "Estructura|Origen, nombre de la rama, título y descripción del PR"
  "Commits / Commits|Conventional Commits, sin co-autoría, 3 commits o más, menos de 100 archivos por commit, sin archivos ignorados ni documentación fuera del README"
  "Secretos / Secretos|gitleaks sobre los commits del PR"
  "Backend|gofmt, go vet, golangci-lint, pruebas con -race contra PostgreSQL real y compilación"
  "Frontend|ESLint, oxlint, pruebas de Vitest y compilación con revisión de tipos"
  "Infraestructura|terraform fmt, validate, terraform test de cada módulo y entorno, y TFLint"
  "Checkov / Checkov|Reglas de seguridad sobre el Terraform, con las propias del proyecto"
  "Trivy / Trivy|Vulnerabilidades y malas configuraciones de la infraestructura"
  "Imagen de la API / Imagen de la API|Construye la imagen ARM de la API y busca vulnerabilidades"
  "Infracost / Infracost|Costo mensual del cambio en cada entorno"
  "Merge automático|Activa el merge si todo pasa y el PR no toca zonas sensibles"
)

resultado() {
  case "$1" in
    success) echo "pasó" ;;
    failure) echo "**falló**" ;;
    cancelled) echo "cancelado" ;;
    skipped) echo "omitido" ;;
    neutral) echo "sin resultado" ;;
    *) echo "en curso" ;;
  esac
}

duracion() {
  [[ -z "$2" ]] && { echo "—"; return; }
  local segundos=$(($(date -d "$2" +%s) - $(date -d "$1" +%s)))
  echo "$((segundos / 60)) min $((segundos % 60)) s"
}

echo "### Pasos del pipeline"
echo
echo "Commit \`${SHA:0:7}\`. Se actualiza solo cada vez que termina un paso."
echo
echo "| Paso | Qué revisa | Resultado | Duración |"
echo "|---|---|---|---|"
for paso in "${pasos[@]}"; do
  nombre=${paso%%|*}
  detalle=${paso#*|}
  # El último intento de cada paso es el que empezó más tarde.
  fila=$(awk -F '\t' -v n="$nombre" '$1 == n' <<< "$checks" | sort -t $'\t' -k3 | tail -1)
  if [[ -z "$fila" ]]; then
    echo "| ${nombre%% / *} | $detalle | no corrió | — |"
    continue
  fi
  IFS=$'\t' read -r _ estado inicio fin enlace <<< "$fila"
  echo "| [${nombre%% / *}]($enlace) | $detalle | $(resultado "$estado") | $(duracion "$inicio" "$fin") |"
done
