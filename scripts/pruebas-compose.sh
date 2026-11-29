#!/usr/bin/env bash
set -euo pipefail

temporal=$(mktemp -d)
proyecto="iva-prueba-$(openssl rand -hex 5)"
umask 077
clave=$(openssl rand -hex 24)
sed "s/replace-with-postgres-password/$clave/" .env.example > "$temporal/entorno"
unset clave
cat > "$temporal/imagenes.yaml" <<'YAML'
services:
  backend:
    image: servicio-iva-api:ci-amd64
    ports: !override ["127.0.0.1::8080"]
  migrate:
    image: servicio-iva-migrate:ci-amd64
  frontend:
    image: servicio-iva-web:ci-amd64
    ports: !override ["127.0.0.1::8080"]
  mailpit:
    ports: !override ["127.0.0.1::8025"]
YAML

compose=(docker compose --profile dev --env-file "$temporal/entorno" -p "$proyecto"
  -f docker-compose.yaml -f "$temporal/imagenes.yaml")
limpiar() {
  "${compose[@]}" down --volumes
  rm -rf -- "$temporal"
}
trap limpiar EXIT

"${compose[@]}" up --detach --no-build --wait --wait-timeout 90
"${compose[@]}" exec -T postgres sh -ec \
  'psql -X -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atc "SELECT EXISTS (SELECT 1 FROM goose_db_version)"' | grep -x t
api="http://$("${compose[@]}" port backend 8080)"
web="http://$("${compose[@]}" port frontend 8080)"
curl -fsS --max-time 5 "$api/healthz" | jq -e '.estado == "ok"'
curl -fsS --max-time 5 "$api/readyz" | jq -e '.estado == "ok"'
test "$(curl -fsS --max-time 5 "$web/healthz")" = ok
curl -fsS --max-time 5 "$web/" > "$temporal/pagina.html"
grep -F '<title>Resumen de IVA</title>' "$temporal/pagina.html"
curl -fsS --max-time 5 "$web/api/periodos-iva?desde=2026-11" |
  jq -e '.periodos | length == 1 and .[0].periodo == "2026-11"'
curl -fsS --max-time 5 -D "$temporal/cabeceras" -o "$temporal/resumen.xlsx" \
  "$web/api/periodos-iva/exportaciones?desde=2026-11"
grep -Fi 'content-type: application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' "$temporal/cabeceras"
grep -Fi 'content-disposition: attachment; filename="resumen-iva.xlsx"' "$temporal/cabeceras"
python3 -m zipfile -t "$temporal/resumen.xlsx"
curl -fsS --retry-connrefused --retry 4 --retry-delay 1 --max-time 5 \
  -o /dev/null "http://$("${compose[@]}" port mailpit 8025)/readyz"
