#!/usr/bin/env bash
set -euo pipefail

# Uso: subir-lambdas.sh <entorno> <bucket de artefactos> <etiqueta>
# Una Lambda es un programa de backend/cmd que arranca con aws-lambda-go. Su zip queda en
# lambdas/<nombre>/<etiqueta>.zip; si ya está, es exactamente este código y no se construye de nuevo.
entorno=$1
bucket=$2
etiqueta=$3

lambdas=()
while IFS= read -r archivo; do
  lambdas+=("$(basename "$(dirname "$archivo")")")
done < <(grep -l '"github.com/aws/aws-lambda-go/lambda"' backend/cmd/*/main.go 2>/dev/null || true)

if [[ ${#lambdas[@]} -eq 0 ]]; then
  echo "Todavía no hay Lambdas en backend/cmd."
  exit 0
fi

salida=$(mktemp -d)
for nombre in "${lambdas[@]}"; do
  clave="lambdas/$nombre/$etiqueta.zip"
  if aws s3api head-object --bucket "$bucket" --key "$clave" > /dev/null 2>&1; then
    echo "La Lambda $nombre ya tiene su zip $etiqueta; se despliega sin construirla de nuevo."
    continue
  fi
  # qa y prod despliegan el zip que ya pasó por dev; si no está, ese código no pasó por dev.
  if [[ "$entorno" != "dev" ]]; then
    echo "::error::El zip de la Lambda $nombre no está en $bucket/$clave. Solo dev construye las Lambdas, así que este código debe pasar primero por dev."
    exit 1
  fi
  (
    cd backend
    GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -trimpath -ldflags="-s -w" \
      -o "$salida/$nombre/bootstrap" "./cmd/$nombre"
  )
  (cd "$salida/$nombre" && zip -q -X "$salida/$nombre.zip" bootstrap)
  aws s3 cp "$salida/$nombre.zip" "s3://$bucket/$clave" --only-show-errors
  echo "La Lambda $nombre quedó en $bucket/$clave."
done
