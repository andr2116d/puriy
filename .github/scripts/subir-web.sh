#!/usr/bin/env bash
set -euo pipefail

# Uso: subir-web.sh <carpeta del entorno> <carpeta del build>
# Sube la web construida al bucket del entorno e invalida la caché de CloudFront.
entorno=$1
build=$2

bucket=$(terraform -chdir="$entorno" output -raw web_bucket_id)
distribucion=$(terraform -chdir="$entorno" output -raw web_distribucion_id)

# El config.json de cada entorno lo escribe Terraform; el del build es el de local.
rm -f "$build/config.json"

# Los archivos de assets llevan un hash en el nombre, así que nunca cambian y se guardan un año.
# Se suben primero, para que el index.html nuevo nunca apunte a un archivo que todavía no está.
aws s3 sync "$build/assets" "s3://$bucket/assets" \
  --cache-control "public, max-age=31536000, immutable"

# El resto, sobre todo index.html, no se guarda en caché. Los assets viejos se quedan para quien
# todavía tiene abierta la versión anterior; las versiones viejas del bucket se borran solas.
aws s3 sync "$build" "s3://$bucket" \
  --exclude "assets/*" \
  --exclude "config.json" \
  --cache-control "no-cache" \
  --delete

aws cloudfront create-invalidation --distribution-id "$distribucion" --paths "/*" --query 'Invalidation.Id' --output text
