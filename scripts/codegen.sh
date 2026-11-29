#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
temporal=$(mktemp -d)
trap 'rm -rf -- "$temporal"' EXIT

go -C apps/api run ./cmd/api -openapi > "$temporal/openapi.yaml"
go -C apps/api run ./cmd/api -xlsx-demo > "$temporal/periodos-simulados.xlsx"
pnpm --filter @servicio-iva/web exec openapi-typescript \
  "$temporal/openapi.yaml" -o "$temporal/schema.d.ts"
pnpm exec prettier --write --config .prettierrc.json "$temporal/schema.d.ts"
install -m 0644 "$temporal/openapi.yaml" contracts/openapi.yaml
install -m 0644 "$temporal/schema.d.ts" apps/web/src/api/schema.d.ts
install -m 0644 "$temporal/periodos-simulados.xlsx" apps/web/src/mocks/periodos-simulados.xlsx
