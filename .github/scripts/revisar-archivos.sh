#!/usr/bin/env bash
set -euo pipefail

prohibidos=$(git log --no-merges --diff-filter=ACMR --name-only --format= "$DESDE..$HASTA" \
  | sort -u | git check-ignore --no-index --stdin || true)

if [[ -n "$prohibidos" ]]; then
  while IFS= read -r archivo; do
    echo "::error file=$archivo::$archivo está en el .gitignore y no se sube al repo."
  done <<< "$prohibidos"
  exit 1
fi
