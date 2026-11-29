#!/usr/bin/env bash
set -euo pipefail

paquete_dir=entrega/paquete
imagenes_dir=entrega/imagenes
evidencia=entrega/release
revision=$(git rev-parse HEAD)
test "$revision" = "$(git rev-parse "$GITHUB_REF^{commit}")"
version=$(node -p 'require("./apps/web/paquete/package.json").version')
paquete=$(node -p 'require("./apps/web/paquete/package.json").name')
test "$GITHUB_REF_NAME" = "v$version"

for carpeta in "$paquete_dir" "$imagenes_dir"; do
  (cd "$carpeta" && sha256sum --check SHA256SUMS)
  test "$(cat "$carpeta/revision")" = "$revision"
done
archivos_paquete=("$paquete_dir"/*.tgz)
test "${#archivos_paquete[@]}" -eq 1
test -f "${archivos_paquete[0]}"

mkdir -p "$evidencia"
cp "${archivos_paquete[0]}" "$paquete_dir/openapi.yaml" "$imagenes_dir/"*.cdx.json "$evidencia/"
printf '%s\n' "$revision" > "$evidencia/commit.txt"
cp "$imagenes_dir/SHA256SUMS" "$evidencia/imagenes-verificadas.sha256"
test ! -e "$evidencia/imagenes.txt"

temporal=$(mktemp -d)
trap 'rm -rf -- "$temporal"' EXIT
if gh release view "$GITHUB_REF_NAME" --json isDraft --jq '.isDraft' > "$temporal/release" 2>/dev/null; then
  if [[ "$(cat "$temporal/release")" != true ]]; then
    gh release download "$GITHUB_REF_NAME" --pattern commit.txt --dir "$temporal"
    if ! cmp -s "$temporal/commit.txt" "$evidencia/commit.txt"; then
      printf 'La release %s ya está asociada a otro commit.\n' "$GITHUB_REF_NAME" >&2
      exit 1
    fi
    printf 'La release %s ya está publicada para este commit.\n' "$GITHUB_REF_NAME"
    exit 0
  fi
fi

printf '%s' "$GH_TOKEN" | docker login ghcr.io --username "$GITHUB_ACTOR" --password-stdin
identidad="$GITHUB_SERVER_URL/$GITHUB_WORKFLOW_REF"
emisor=https://token.actions.githubusercontent.com
corto=${revision:0:7}
for imagen in api migrate; do
  repositorio="ghcr.io/${GITHUB_REPOSITORY_OWNER,,}/servicio-iva-$imagen"
  manifiestos=()
  for plataforma in amd64 arm64; do
    local="servicio-iva-$imagen:ci-$plataforma"
    archivo="$imagenes_dir/$imagen-$plataforma"
    docker image load --input "$archivo.tar"
    id=$(cat "$archivo.id")
    test "$(docker image inspect --format '{{.Id}}' "$local")" = "$id"
    test "$(docker image inspect --format '{{.Architecture}}' "$local")" = "$plataforma"
    test "$(docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$local")" = "$revision"

    destino="$repositorio:$corto-$plataforma"
    if ! digest=$(docker buildx imagetools inspect "$destino" --format '{{.Manifest.Digest}}' 2>/dev/null); then
      docker image tag "$local" "$destino"
      docker image push "$destino"
      digest=$(docker buildx imagetools inspect "$destino" --format '{{.Manifest.Digest}}')
    fi
    manifiesto="$repositorio@$digest"
    if [[ "$(docker buildx imagetools inspect --raw "$manifiesto" | jq -er '.config.digest')" != "$id" ]]; then
      printf 'La imagen de %s para %s no coincide con la verificada.\n' "$imagen" "$plataforma" >&2
      exit 1
    fi
    manifiestos+=("$manifiesto")
    printf '%s %s %s\n' "$imagen" "$plataforma" "$manifiesto" >> "$evidencia/imagenes.txt"
  done

  if ! digest=$(docker buildx imagetools inspect "$repositorio:$corto" --format '{{.Manifest.Digest}}' 2>/dev/null); then
    docker buildx imagetools create --tag "$repositorio:$corto" \
      --annotation "index:org.opencontainers.image.revision=$revision" "${manifiestos[@]}"
    digest=$(docker buildx imagetools inspect "$repositorio:$corto" --format '{{.Manifest.Digest}}')
  fi
  referencia="$repositorio@$digest"
  publicados=$(docker buildx imagetools inspect --raw "$referencia" | jq -er '[.manifests[].digest] | sort | join("\n")')
  esperados=$(printf '%s\n' "${manifiestos[@]#*@}" | sort)
  test "$publicados" = "$esperados"
  cosign sign --yes "$referencia"
  cosign verify --certificate-identity "$identidad" --certificate-oidc-issuer "$emisor" "$referencia" >/dev/null
  printf '%s multiarch %s\n' "$imagen" "$referencia" >> "$evidencia/imagenes.txt"
done

integridad="sha512-$(openssl dgst -sha512 -binary "${archivos_paquete[0]}" | openssl base64 -A)"
if publicada=$(npm view "$paquete@$version" dist.integrity --registry=https://npm.pkg.github.com 2> "$temporal/npm-error"); then
  test "$publicada" = "$integridad"
else
  if ! grep -q 'E404' "$temporal/npm-error"; then
    printf 'GitHub Packages rechazó la consulta de %s. Revisa el acceso del repositorio al paquete.\n' "$paquete" >&2
    exit 1
  fi
  npm publish "${archivos_paquete[0]}" --ignore-scripts --registry=https://npm.pkg.github.com
fi

(
  cd "$evidencia"
  sha256sum -- *.tgz *.cdx.json openapi.yaml commit.txt imagenes.txt imagenes-verificadas.sha256 > SHA256SUMS
  cosign sign-blob --yes --bundle entrega.sigstore.json SHA256SUMS
  cosign verify-blob --bundle entrega.sigstore.json --certificate-identity "$identidad" \
    --certificate-oidc-issuer "$emisor" SHA256SUMS
)

if [[ -s "$temporal/release" ]]; then
  gh release upload "$GITHUB_REF_NAME" "$evidencia"/* --clobber
else
  gh release create "$GITHUB_REF_NAME" "$evidencia"/* --draft --verify-tag --generate-notes
fi
gh release edit "$GITHUB_REF_NAME" --draft=false
