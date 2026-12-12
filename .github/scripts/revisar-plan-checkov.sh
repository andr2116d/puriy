#!/usr/bin/env bash
set -euo pipefail

# Uso: revisar-plan-checkov.sh <resultado del plan> <resultado del código>
# Los dos son la salida JSON de Checkov: uno sobre plan.json y otro sobre la carpeta del entorno.
#
# Al revisar el plan, Checkov busca la excepción de cada recurso por su tipo y su nombre, sin mirar
# el módulo: si dos módulos tienen un aws_s3_bucket.this, puede leer la del otro y dar por falla lo
# que está justificado. La revisión del código sí ubica cada recurso en su módulo, así que una falla
# del plan solo cuenta si el código no la tiene como excepción para ese mismo recurso.
plan=$1
codigo=$2

definiciones='def resultados: if type == "array" then .[] else . end | .results // {};'

excepciones=$(jq -c "$definiciones"'[resultados | .skipped_checks // [] | .[] | [.check_id, .resource]] | unique' "$codigo")

pendientes=$(jq -r --argjson excepciones "$excepciones" "$definiciones"'
  [resultados | .failed_checks // [] | .[]
    | select([.check_id, .resource] as $falla | $excepciones | index([$falla]) | not)]
  | unique_by([.check_id, .resource])[]
  | "- \(.check_id) en \(.resource): \(.check_name)"' "$plan")

justificadas=$(jq -r --argjson excepciones "$excepciones" "$definiciones"'
  [resultados | .failed_checks // [] | .[]
    | select([.check_id, .resource] as $falla | $excepciones | index([$falla]))]
  | unique_by([.check_id, .resource])[]
  | "- \(.check_id) en \(.resource)"' "$plan")

if [[ -n "$justificadas" ]]; then
  echo "Fallas del plan que el código ya tiene como excepción justificada:"
  echo "$justificadas"
fi

if [[ -n "$pendientes" ]]; then
  echo "::error::Checkov encontró problemas en el plan:"
  echo "$pendientes"
  exit 1
fi
echo "Checkov no encontró problemas en el plan."
