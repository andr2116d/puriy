#!/usr/bin/env bash
set -euo pipefail

modulos=$(dirname "$0")
definiciones='
  include "severidades";
  def fallas: [.Results // [] | .[] | .Target as $archivo | .Misconfigurations // [] | .[] | . + {archivo: $archivo}];
  def bloqueantes: [fallas[] | select(grave)];
'

jq -L "$modulos" -r "$definiciones"'
  fallas as $fallas
  | ($fallas | length) as $cantidad
  | (bloqueantes | length) as $graves
  | if $cantidad == 0 then
      "### Trivy no encontró problemas en la infraestructura"
    else
      "### Trivy encontró \($cantidad) \(if $cantidad == 1 then "problema" else "problemas" end) en la infraestructura, \($graves) de severidad crítica o alta",
      "",
      "Los de severidad crítica y alta bloquean el PR; los de severidad media y baja solo avisan. Cada uno se corrige en el Terraform, o se marca como excepción justificada con `#trivy:ignore:ID razón` en la línea anterior al recurso.",
      (severidades[] as $severidad
        | [$fallas[] | select(.Severity == $severidad.clave)]
        | select(length > 0)
        | "",
          "#### \($severidad.nombre) (\(length))",
          "",
          "| Archivo | Líneas | Recurso | Problema | Cómo corregirlo |",
          "|---|---|---|---|---|",
          (sort_by(.archivo, .CauseMetadata.StartLine, .ID) | .[] |
            "| `\(.archivo)` | \(.CauseMetadata.StartLine)-\(.CauseMetadata.EndLine) | `\(.CauseMetadata.Resource)` | \(.Title) (`\(.ID)`) | \(.Resolution) ([guía](\(.PrimaryURL))) |"))
    end
' "$1"

excepciones=$(grep -rn --include='*.tf' '#trivy:ignore:' infra 2>/dev/null || true)
if [[ -n "$excepciones" ]]; then
  printf '\n#### Excepciones justificadas\n\n'
  while IFS= read -r linea; do
    ubicacion=${linea%%:*}:$(cut -d: -f2 <<< "$linea")
    regla=$(sed -E 's/.*#trivy:ignore:([^[:space:]]+).*/\1/' <<< "$linea")
    razon=$(sed -E 's/.*#trivy:ignore:[^[:space:]]+[[:space:]]*//' <<< "$linea")
    echo "- \`$ubicacion\`: $regla, ${razon:-sin razón}"
  done <<< "$excepciones"
fi

[[ "$(jq -L "$modulos" "$definiciones"'bloqueantes | length' "$1")" -eq 0 ]]
