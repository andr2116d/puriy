#!/usr/bin/env bash
set -euo pipefail

# Uso: compilar-funciones.sh <carpeta-de-salida>
# Una Lambda es un programa de backend/cmd que arranca con aws-lambda-go, igual que en el pipeline.
# Cada una sale como <carpeta-de-salida>/<nombre>.zip, con el binario bootstrap para ARM en la raíz.
salida=$1
mkdir -p "$salida"
salida=$(cd "$salida" && pwd)
cd "$(dirname "$0")/../../backend"

version=$(go list -m -f '{{.Version}}' github.com/aws/aws-lambda-go)
temporal=$(mktemp -d)
trap 'rm -rf "$temporal"' EXIT

for archivo in $(grep -l '"github.com/aws/aws-lambda-go/lambda"' cmd/*/main.go); do
  carpeta=$(dirname "$archivo")
  nombre=$(basename "$carpeta")
  GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -trimpath -ldflags="-s -w" -o "$temporal/$nombre/bootstrap" "./$carpeta"
  # Lambda exige que bootstrap sea ejecutable; esta herramienta lo marca así también desde Windows.
  go run "github.com/aws/aws-lambda-go/cmd/build-lambda-zip@$version" -o "$salida/$nombre.zip" "$temporal/$nombre/bootstrap"
  echo "Compilada la función $nombre."
done
