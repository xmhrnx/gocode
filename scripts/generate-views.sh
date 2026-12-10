#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
shopt -s globstar
mode=${1:-}
if [[ -n "$mode" && "$mode" != --check ]]; then
  echo "Usage: bash scripts/generate-views.sh [--check]" >&2
  exit 2
fi
tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT
for source in ui/**/*.gox; do
  generated=${source%.gox}_gox.go
  go run github.com/xmhrnx/giode-cli/cmd/giode@v0.1.50-alpha.1 generate "$source" > "$tmp"
  gofmt -w "$tmp"
  if [[ "$mode" == --check ]]; then
    diff -u "$generated" "$tmp"
  elif ! cmp -s "$generated" "$tmp"; then
    cp "$tmp" "$generated"
    chmod 644 "$generated"
  fi
done
