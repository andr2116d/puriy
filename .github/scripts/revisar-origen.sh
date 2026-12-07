#!/usr/bin/env bash
set -euo pipefail

case "$DESTINO" in
  qa) permitido=dev ;;
  main) permitido=qa ;;
  *) exit 0 ;;
esac

if [[ "$ORIGEN" != "$permitido" ]]; then
  echo "::error::A $DESTINO solo entran PR desde $permitido, y este viene de $ORIGEN."
  exit 1
fi
