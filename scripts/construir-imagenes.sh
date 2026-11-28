#!/usr/bin/env bash
set -euo pipefail

salida=${1:?Indica dónde guardar los archivos de imagen}
revision=$(git rev-parse HEAD)
fuente=${GITHUB_SERVER_URL:-https://github.com}/${GITHUB_REPOSITORY:-Sebastianeytor/servicio-iva}
plataformas=(amd64)
if [[ "${GITHUB_REF:-}" == refs/tags/v* ]]; then
  plataformas+=(arm64)
fi

mkdir -p "$salida"
printf '%s\n' "$revision" > "$salida/revision"

for imagen in api migrate web; do
  archivo=apps/api/Dockerfile
  argumentos=(--build-arg "VERSION=${revision:0:7}")
  case "$imagen" in
    migrate) archivo=apps/api/Dockerfile.migrate; argumentos=() ;;
    web) archivo=apps/web/Dockerfile ;;
  esac

  for plataforma in "${plataformas[@]}"; do
    if [[ "$imagen" == web && "$plataforma" != amd64 ]]; then continue; fi
    nombre="$imagen-$plataforma"
    etiqueta="servicio-iva-$imagen:ci-$plataforma"
    docker buildx build --load --pull --provenance=false --platform "linux/$plataforma" \
      --file "$archivo" --tag "$etiqueta" \
      --label "org.opencontainers.image.revision=$revision" \
      --label "org.opencontainers.image.source=$fuente" "${argumentos[@]}" .
    docker image inspect --format '{{.Id}}' "$etiqueta" > "$salida/$nombre.id"
    docker image save --output "$salida/$nombre.tar" "$etiqueta"
  done
done
