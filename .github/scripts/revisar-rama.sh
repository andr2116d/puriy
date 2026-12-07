#!/usr/bin/env bash
set -euo pipefail

if [[ "$RAMA" == "dev" || "$RAMA" == "qa" ]]; then
  exit 0
fi

tipos=$(node --input-type=module -e "
  const { default: config } = await import('@commitlint/config-conventional')
  console.log(config.rules['type-enum'][2].join('|'))
")

if [[ ! "$RAMA" =~ ^($tipos)/[a-z0-9]+(-[a-z0-9]+)*$ ]]; then
  echo "::error::La rama \"$RAMA\" no sigue el formato tipo/descripcion-corta, por ejemplo feat/reservar-asiento. Los tipos válidos son: ${tipos//|/, }."
  exit 1
fi
