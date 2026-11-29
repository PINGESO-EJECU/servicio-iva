#!/usr/bin/env bash
set -euo pipefail

sin_formato=$(gofmt -l apps/api)
if [[ -n "$sin_formato" ]]; then
  printf 'Archivos pendientes de gofmt:\n%s\n' "$sin_formato" >&2
  exit 1
fi
go -C apps/api vet -tags=e2e ./...
