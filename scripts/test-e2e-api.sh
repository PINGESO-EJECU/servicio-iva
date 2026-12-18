#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
temporal=$(mktemp -d)
contenedor=""
limpiar() {
  if [[ -n "$contenedor" ]]; then
    docker rm -f "$contenedor" >/dev/null 2>&1 || true
  fi
  rm -rf -- "$temporal"
}
trap limpiar EXIT

if [[ -z "${TEST_DATABASE_URL:-}" ]]; then
  imagen=postgres:17.11@sha256:ff87138949ad9a46f32ff23bd6852b52ce024a13dffe9b4087be98292cdd3b4f
  POSTGRES_PASSWORD=$(openssl rand -hex 24)
  export POSTGRES_PASSWORD
  contenedor=$(docker run --detach --rm --publish 127.0.0.1::5432 \
    --env POSTGRES_USER=iva_e2e --env POSTGRES_DB=iva_e2e --env POSTGRES_PASSWORD "$imagen")
  for ((intento = 0; intento < 40; intento++)); do
    if docker exec "$contenedor" pg_isready -h 127.0.0.1 -U iva_e2e -d iva_e2e >/dev/null; then
      break
    fi
    sleep 1
  done
  if ((intento == 40)); then
    printf 'PostgreSQL de E2E no respondió a tiempo\n' >&2
    exit 1
  fi
  direccion=$(docker port "$contenedor" 5432/tcp)
  export TEST_DATABASE_URL="postgres://iva_e2e:$POSTGRES_PASSWORD@$direccion/iva_e2e?sslmode=disable"
  unset POSTGRES_PASSWORD
fi

export GOCOVERDIR="$temporal/cobertura"
export BINARIO_IVA_E2E="$temporal/iva"
export BINARIO_WEB_E2E="$temporal/spa-server"
mkdir "$GOCOVERDIR"
go -C apps/api build -cover -covermode=atomic -coverpkg=./... -o "$BINARIO_IVA_E2E" ./cmd/api
go -C apps/api build -cover -covermode=atomic -coverpkg=./... -o "$BINARIO_WEB_E2E" ./cmd/spa-server
go -C apps/api test -tags=e2e -count=1 -v ./e2e
# Suma la cobertura de las pruebas unitarias (auth, matriz de acceso, cálculo del IVA) al mismo informe.
go -C apps/api test -count=1 -cover -covermode=atomic -coverpkg=./... ./internal/... -args -test.gocoverdir="$GOCOVERDIR"
compgen -G "$GOCOVERDIR/covcounters.*" >/dev/null
go tool covdata textfmt -i "$GOCOVERDIR" -o "$temporal/cobertura.out"
go -C apps/api tool cover -func="$temporal/cobertura.out" | tail -n 1
sed 's|^servicio-iva/|apps/api/|' "$temporal/cobertura.out" > coverage.out
