#!/usr/bin/env bash
set -euo pipefail

modulos=$(dirname "$0")
definiciones='
  include "severidades";
  def vulnerabilidades: [.Results // [] | .[] | .Target as $donde | .Vulnerabilities // [] | .[] | . + {donde: $donde}];
  def con_arreglo: (.FixedVersion // "") != "";
  def bloqueantes: [vulnerabilidades[] | select(grave and con_arreglo)];
'

jq -L "$modulos" -r "$definiciones"'
  vulnerabilidades as $todas
  | ($todas | length) as $cantidad
  | (bloqueantes | length) as $graves
  | if $cantidad == 0 then
      "### La imagen de la API no tiene vulnerabilidades conocidas"
    else
      "### La imagen de la API tiene \($cantidad) \(if $cantidad == 1 then "vulnerabilidad" else "vulnerabilidades" end), \($graves) \(if $graves == 1 then "crítica o alta" else "críticas o altas" end) con arreglo disponible",
      "",
      "Las críticas y altas que ya tienen versión corregida bloquean el PR, y se arreglan actualizando la imagen base del Dockerfile o la dependencia en go.mod. Las que todavía no tienen arreglo solo avisan.",
      (severidades[] as $severidad
        | [$todas[] | select(.Severity == $severidad.clave)]
        | select(length > 0)
        | "",
          "#### \($severidad.nombre) (\(length))",
          "",
          "| Paquete | Dónde | Instalada | Corregida en | Vulnerabilidad |",
          "|---|---|---|---|---|",
          (sort_by(.PkgName, .VulnerabilityID) | .[] |
            "| `\(.PkgName)` | `\(.donde)` | \(.InstalledVersion) | \(if con_arreglo then .FixedVersion else "sin arreglo todavía" end) | [\(.VulnerabilityID)](\(.PrimaryURL // "https://avd.aquasec.com/nvd/\(.VulnerabilityID | ascii_downcase)")) \(.Title // "") |"))
    end
' "$1"

[[ "$(jq -L "$modulos" "$definiciones"'bloqueantes | length' "$1")" -eq 0 ]]
