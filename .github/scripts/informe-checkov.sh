#!/usr/bin/env bash
set -euo pipefail

definiciones='
  def resultados: if type == "array" then .[] else . end | .results // {};
  def fallas: [resultados | .failed_checks // [] | .[]];
  def excepciones: [resultados | .skipped_checks // [] | .[]];
  def ruta: .repo_file_path | ltrimstr("/");
'

jq -r "$definiciones"'
  fallas as $fallas
  | ($fallas | length) as $cantidad
  | "<!-- checkov -->",
    if $cantidad == 0 then
      "### Checkov no encontró problemas en la infraestructura"
    else
      "### Checkov encontró \($cantidad) \(if $cantidad == 1 then "problema" else "problemas" end) en la infraestructura",
      "",
      "Cada uno se corrige en el Terraform siguiendo su guía. Si es una excepción justificada, se marca dentro del recurso con `#checkov:skip=ID:razón`.",
      ($fallas | group_by(ruta) | .[] |
        "",
        "#### `\(.[0] | ruta)`",
        "",
        "| Líneas | Recurso | Problema | Guía |",
        "|---|---|---|---|",
        (sort_by(.file_line_range[0], .check_id) | .[] |
          "| \(.file_line_range | map(tostring) | join("-")) | `\(.resource)` | \(.check_name) (`\(.check_id)`) | \(if .guideline then "[cómo corregirlo](\(.guideline))" else "-" end) |"))
    end,
    if (excepciones | length) > 0 then
      "",
      "#### Excepciones justificadas",
      "",
      (excepciones | sort_by(ruta, .file_line_range[0]) | .[] |
        "- `\(.resource)` en `\(ruta)`: \(.check_id), \(.check_result.suppress_comment // "sin razón")")
    else empty end
' "$1"

[[ "$(jq "$definiciones"'fallas | length' "$1")" -eq 0 ]]
