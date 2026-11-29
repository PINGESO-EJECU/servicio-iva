#!/usr/bin/env bash
set -euo pipefail

directorio=$(realpath "${1:?Indica dónde están los archivos de imagen}")
cache=$(mktemp -d)
trap 'rm -rf -- "$cache"' EXIT
trivy=aquasec/trivy:${TRIVY_VERSION:-v0.76.1}
trivy=${trivy/:v/:}
ejecutar_trivy=(docker run --rm --user "$(id -u):$(id -g)"
  --env TRIVY_CACHE_DIR=/cache-trivy --volume "$cache:/cache-trivy")
dockle=goodwithtech/dockle:${DOCKLE_VERSION:-v0.4.15}
resultado=0

for archivo in "$directorio"/*.tar; do
  nombre=$(basename "$archivo" .tar)
  printf '\nImagen %s\n' "$nombre"
  "${ejecutar_trivy[@]}" -v "$archivo:/imagen.tar:ro" \
    "$trivy" image --input /imagen.tar --scanners vuln,secret --severity HIGH,CRITICAL \
    --ignore-unfixed --exit-code 1 --no-progress || resultado=1
  docker run --rm --network none -v "$archivo:/imagen.tar:ro" "$dockle" \
    --input /imagen.tar --exit-code 1 --exit-level warn || resultado=1

  if [[ "${GITHUB_REF:-}" == refs/tags/v* && "$nombre" != web-* ]]; then
    "${ejecutar_trivy[@]}" -v "$archivo:/imagen.tar:ro" \
      "$trivy" image --input /imagen.tar --format cyclonedx --no-progress \
      > "$directorio/$nombre.cdx.json" || resultado=1
  fi
done

exit "$resultado"
