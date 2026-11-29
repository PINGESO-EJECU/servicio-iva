#!/usr/bin/env bash
set -euo pipefail

destino=${1:?Indica dónde guardar el paquete}
version=$(node -p 'require("./apps/web/paquete/package.json").version')
nombre=$(node -p 'require("./apps/web/paquete/package.json").name')
revision=$(git rev-parse HEAD)

test -n "$version"
if [[ "${GITHUB_REF:-}" == refs/tags/v* ]]; then
  if [[ "$GITHUB_REF_NAME" != "v$version" ]]; then
    printf 'La etiqueta debe ser v%s, la versión del paquete UI.\n' "$version" >&2
    exit 1
  fi
  if [[ "$nombre" != "@${GITHUB_REPOSITORY_OWNER,,}/servicio-iva-ui" ]]; then
    printf 'El scope del paquete UI debe coincidir con el propietario del repositorio.\n' >&2
    exit 1
  fi
  if ! git merge-base --is-ancestor "$revision" origin/main; then
    printf 'La etiqueta de entrega debe apuntar a un commit que esté en main.\n' >&2
    exit 1
  fi
fi

mkdir -p "$destino"
destino=$(realpath "$destino")
pnpm --dir apps/web/paquete pack --pack-destination "$destino"
cp contracts/openapi.yaml "$destino/openapi.yaml"
printf '%s\n' "$revision" > "$destino/revision"
(cd "$destino" && sha256sum -- *.tgz openapi.yaml revision > SHA256SUMS)
