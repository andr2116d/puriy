#!/usr/bin/env bash
set -euo pipefail

# Uso: ultimo-desplegado.sh <entorno>
# Escribe el commit del último despliegue exitoso del entorno, el que GitHub anota al terminar bien
# un trabajo del workflow Despliegue con ese environment. El apagado nocturno usa el mismo
# environment, pero no cuenta: destruir no cambia qué código es el último que llegó. Sin ninguno,
# no escribe nada y el costo se compara contra cero.
entorno=$1

gh api "repos/$GITHUB_REPOSITORY/deployments?environment=$entorno&per_page=30" --jq '.[] | "\(.id) \(.sha)"' |
  while read -r id sha; do
    estado=$(gh api "repos/$GITHUB_REPOSITORY/deployments/$id/statuses?per_page=1" --jq '.[0] | "\(.state) \(.log_url)"')
    read -r resultado enlace <<< "$estado"
    corrida=$(sed -n 's#.*/actions/runs/\([0-9]*\).*#\1#p' <<< "$enlace")
    if [[ "$resultado" != "success" || -z "$corrida" ]]; then
      continue
    fi
    if [[ "$(gh api "repos/$GITHUB_REPOSITORY/actions/runs/$corrida" --jq '.name')" == "Despliegue" ]]; then
      echo "$sha"
      exit 0
    fi
  done
