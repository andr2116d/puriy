#!/usr/bin/env bash
set -euo pipefail

terraform -chdir="$1" show -json "$2" \
  | jq -c '[.resource_changes // [] | .[] | select(.mode == "managed" and .change.actions != ["no-op"]) | {address, actions: .change.actions}] | sort_by(.address)' \
  | sha256sum \
  | cut -d' ' -f1
