#!/usr/bin/env bash
set -euo pipefail

texto=$(printf '%s\n' "${DESCRIPCION:-}" | tr -d '\r' | perl -0pe 's/<!--.*?-->//gs' | sed 's/[[:space:]]*$//')
errores=0

contenido_de() {
  printf '%s\n' "$texto" | awk -v titulo="## $1" '
    $0 == titulo { dentro = 1; next }
    /^## / { dentro = 0 }
    dentro && NF { print }'
}

for seccion in "Qué cambia" "Por qué" "Cómo probarlo" "Casos probados" "Revisión"; do
  if ! printf '%s\n' "$texto" | grep -qxF "## $seccion"; then
    echo "::error::Falta la sección \"$seccion\" de la plantilla."
    errores=1
  elif [ -z "$(contenido_de "$seccion")" ]; then
    echo "::error::La sección \"$seccion\" está vacía."
    errores=1
  fi
done

if contenido_de "Revisión" | grep -q '^- \[ \]'; then
  echo "::error::Quedan puntos sin marcar en la sección \"Revisión\"."
  errores=1
fi

exit "$errores"
