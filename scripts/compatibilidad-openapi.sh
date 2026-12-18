#!/usr/bin/env bash
set -euo pipefail

base=${1:-}
if [[ -z "$base" || "$base" =~ ^0+$ ]]; then
  base=$(git rev-parse HEAD^)
fi
git cat-file -e "$base^{commit}"

if ! git cat-file -e "$base:contracts/openapi.yaml" 2>/dev/null; then
  printf 'El commit %s precede a la primera versión del contrato.\n' "$base"
  exit 0
fi

temporal=$(mktemp -d)
trap 'rm -rf -- "$temporal"' EXIT
git show "$base:contracts/openapi.yaml" > "$temporal/openapi.yaml"
go run "github.com/oasdiff/oasdiff@${OASDIFF_VERSION:-v1.35.0}" \
  breaking "$temporal/openapi.yaml" contracts/openapi.yaml --fail-on ERR \
  --err-ignore contracts/cambios-incompatibles-aceptados.txt
