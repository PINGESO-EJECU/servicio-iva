#!/usr/bin/env bash
set -euo pipefail

directorio=$(realpath "${1:?Indica dónde están los archivos de imagen}")
cache=$(mktemp -d)
trap 'rm -rf -- "$cache"' EXIT
trivy=aquasec/trivy:${TRIVY_VERSION:-v0.76.1}
trivy=${trivy/:v/:}
dockle=goodwithtech/dockle:${DOCKLE_VERSION:-v0.4.15}
resultado=0

for archivo in "$directorio"/*.tar; do
  nombre=$(basename "$archivo" .tar)
  printf '\nImagen %s\n' "$nombre"
  docker run --rm -v "$archivo:/imagen.tar:ro" -v "$cache:/root/.cache/trivy" \
    "$trivy" image --input /imagen.tar --scanners vuln,secret --severity HIGH,CRITICAL \
    --ignore-unfixed --exit-code 1 --no-progress || resultado=1
  docker run --rm --network none -v "$archivo:/imagen.tar:ro" "$dockle" \
    --input /imagen.tar --exit-code 1 --exit-level warn || resultado=1

  if [[ "${GITHUB_REF:-}" == refs/tags/v* && "$nombre" != web-* ]]; then
    docker run --rm -v "$archivo:/imagen.tar:ro" -v "$cache:/root/.cache/trivy" \
      "$trivy" image --input /imagen.tar --format cyclonedx --no-progress \
      > "$directorio/$nombre.cdx.json" || resultado=1
  fi
done

exit "$resultado"
