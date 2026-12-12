#!/usr/bin/env bash
set -euo pipefail

# Uso: DESDE=<base> HASTA=<punta> [PROMOCION=true] revisar-archivos.sh
# Ningún commit del rango puede subir un archivo del .gitignore. En una promoción (dev a qa o qa a
# main) cada commit ya pasó esta revisión al entrar a dev y su historia ya es pública, así que
# solo se revisa lo que queda en la punta: un archivo que se subió y después se borró ya no importa.
candidatos=$(git log --no-merges --diff-filter=ACMR --name-only --format= "$DESDE..$HASTA" | sort -u)

if [[ "${PROMOCION:-false}" == true ]]; then
  candidatos=$(
    while IFS= read -r archivo; do
      if [[ -n "$archivo" ]] && git cat-file -e "$HASTA:$archivo" 2>/dev/null; then
        echo "$archivo"
      fi
    done <<< "$candidatos"
  )
fi

prohibidos=""
if [[ -n "$candidatos" ]]; then
  prohibidos=$(git check-ignore --no-index --stdin <<< "$candidatos" || true)
fi

# La documentación del repo es el README; la plantilla de los PR es la única otra excepción.
documentos=$(grep -E '\.md$' <<< "$candidatos" | grep -vE '^(README\.md|\.github/.+\.md)$' || true)

errores=0
if [[ -n "$prohibidos" ]]; then
  while IFS= read -r archivo; do
    echo "::error file=$archivo::$archivo está en el .gitignore y no se sube al repo."
  done <<< "$prohibidos"
  errores=1
fi
if [[ -n "$documentos" ]]; then
  while IFS= read -r archivo; do
    echo "::error file=$archivo::La documentación va en el README.md; $archivo no se sube al repo."
  done <<< "$documentos"
  errores=1
fi
exit "$errores"
