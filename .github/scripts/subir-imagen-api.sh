#!/usr/bin/env bash
set -euo pipefail

# Uso: subir-imagen-api.sh <entorno> <repositorio> <etiqueta>
# La etiqueta sale del contenido de backend, así que si ya está en ECR es exactamente esta imagen.
entorno=$1
repositorio=$2
etiqueta=$3

if salida=$(aws ecr describe-images --repository-name "$repositorio" --image-ids "imageTag=$etiqueta" 2>&1); then
  echo "La imagen $repositorio:$etiqueta ya está en ECR; se despliega sin construirla de nuevo."
  exit 0
fi

if [[ "$salida" != *ImageNotFoundException* ]]; then
  echo "::error::No se pudo revisar si la imagen está en ECR: $salida"
  exit 1
fi

# qa y prod despliegan la imagen que ya pasó por dev; si no está, ese código no pasó por dev.
if [[ "$entorno" != "dev" ]]; then
  echo "::error::La imagen $repositorio:$etiqueta no está en ECR. Solo dev construye imágenes, así que este código debe pasar primero por dev."
  exit 1
fi

registro=$(aws ecr describe-repositories --repository-names "$repositorio" --query 'repositories[0].repositoryUri' --output text)
aws ecr get-login-password | docker login --username AWS --password-stdin "${registro%%/*}"

# Fargate corre en ARM; el Dockerfile compila para ARM desde la máquina que construye, sin emular.
docker buildx create --use > /dev/null
docker buildx build backend \
  --platform linux/arm64 \
  --provenance=false \
  --sbom=false \
  --tag "$registro:$etiqueta" \
  --push
