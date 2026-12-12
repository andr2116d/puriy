#!/usr/bin/env bash
set -euo pipefail

marca="<!-- $1 -->"
cuerpo=$(mktemp)
{ echo "$marca"; cat "$2"; } > "$cuerpo"

id=$(gh api "repos/$GH_REPO/issues/$PR/comments" --paginate \
  -q ".[] | select(.user.login == \"github-actions[bot]\" and (.body | startswith(\"$marca\"))) | .id" | head -1)

if [[ -n "$id" ]]; then
  gh api --method PATCH "repos/$GH_REPO/issues/comments/$id" -F body=@"$cuerpo" > /dev/null
else
  gh pr comment "$PR" --repo "$GH_REPO" --body-file "$cuerpo"
fi
