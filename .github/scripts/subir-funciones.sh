#!/usr/bin/env bash
set -euo pipefail

# Uso: subir-funciones.sh <entorno> <bucket> <etiqueta>
# La etiqueta sale del contenido de backend, así que si el zip ya está en el bucket es exactamente
# este código.
entorno=$1
bucket=$2
etiqueta=$3
raiz=$(cd "$(dirname "$0")/../.." && pwd)

faltan=()
for carpeta in "$raiz"/backend/cmd/*/; do
  nombre=$(basename "$carpeta")
  if [[ "$nombre" == "api" ]]; then
    continue
  fi
  clave="funciones/$nombre/$etiqueta.zip"
  if salida=$(aws s3api head-object --bucket "$bucket" --key "$clave" 2>&1); then
    echo "El zip $clave ya está en el bucket; se despliega sin compilarlo de nuevo."
    continue
  fi
  if [[ "$salida" != *"Not Found"* ]]; then
    echo "::error::No se pudo revisar si $clave está en el bucket: $salida"
    exit 1
  fi
  faltan+=("$nombre")
done

if [[ ${#faltan[@]} -eq 0 ]]; then
  exit 0
fi

# qa y prod despliegan los zips que ya pasaron por dev; si no están, ese código no pasó por dev.
if [[ "$entorno" != "dev" ]]; then
  echo "::error::Faltan los zips de ${faltan[*]} con la etiqueta $etiqueta. Solo dev compila funciones, así que este código debe pasar primero por dev."
  exit 1
fi

compilados=$(mktemp -d)
trap 'rm -rf "$compilados"' EXIT
"$raiz/.github/scripts/compilar-funciones.sh" "$compilados"
for nombre in "${faltan[@]}"; do
  aws s3 cp "$compilados/$nombre.zip" "s3://$bucket/funciones/$nombre/$etiqueta.zip" --only-show-errors
  echo "Subido el zip de $nombre."
done
