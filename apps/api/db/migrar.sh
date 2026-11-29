#!/bin/sh
set -eu

: "${DATABASE_URL:?Falta DATABASE_URL para ejecutar Goose}"
export GOOSE_DRIVER=postgres GOOSE_DBSTRING="$DATABASE_URL"
export GOOSE_MIGRATION_DIR=/app/db/migrations

for archivo in "$GOOSE_MIGRATION_DIR"/*.sql; do
  if [ -f "$archivo" ]; then
    exec goose -env=none up
  fi
done

printf '%s\n' 'Sin migraciones de dominio. Goose comprobará la versión de la base.'
exec goose -env=none version
