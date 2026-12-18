# CI y publicación del servicio de IVA

## Comprobación local

Usa Go 1.26.12, Node 22.22.0, pnpm 10.13.1 y Docker Compose. Los comandos parten de la
raíz del repositorio.

```sh
pnpm install --frozen-lockfile
go -C apps/api mod download
go -C apps/api mod verify
pnpm codegen
pnpm verify
pnpm test:e2e:api
pnpm audit --audit-level high
```

`pnpm verify` produce `apps/web/coverage/lcov.info`. El E2E produce `coverage.out` con
`go tool covdata textfmt` y rutas desde la raíz. Puede usar `TEST_DATABASE_URL` de una
base de pruebas ya disponible. Si la variable está vacía, crea PostgreSQL y lo elimina
al terminar. La cobertura de SonarQube se mide sobre código nuevo del proyecto.

La exportación usa [Excelize v2.11.1](https://github.com/qax-os/excelize/releases/tag/v2.11.1),
fijada en `apps/api/go.mod`. Permite escribir libros XLSX y aplicar formato monetario
con celdas numéricas desde Go. El E2E abre la descarga y revisa tipo de celda, formato,
encabezados, meses e importes. `pnpm codegen` reutiliza ese generador para la planilla de
MSW. `seguridad` y `imagen` revisan la dependencia y los artefactos que la incluyen.

## Hallazgos de seguridad y cómo se resolvieron

Con las versiones originales del DAS, el pipeline fallaba en `seguridad` e `imagen`.

| Hallazgo                                                                                                                                                                                                    | Solución                                                                                                                                    | Resultado                                           |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------- |
| `govulncheck`: 18 vulnerabilidades alcanzables de la biblioteca estándar de Go 1.26.5                                                                                                                       | Go 1.26.5 → 1.26.11, autorizado por el ayudante para todos los grupos                                                                       | 0 vulnerabilidades alcanzables                      |
| `pnpm audit` y Trivy: Vite 8.1.5, [GHSA-587h-7wmj-h5pm](https://github.com/advisories/GHSA-587h-7wmj-h5pm)                                                                                                  | Vite 8.1.5 → 8.1.6, autorizado por el ayudante                                                                                              | Sin hallazgos HIGH                                  |
| Trivy: hallazgos HIGH en las imágenes `api` y `web`                                                                                                                                                         | Se corrigen con Go 1.26.11                                                                                                                  | 0 en ambas imágenes                                 |
| Hito 2 (18-12): `govulncheck` y Trivy reportan GO-2026-7037/7039/7049/7051/7052 (Go 1.26.11, x/net 0.62.0) y Vite 8.1.6 CRITICAL ([GHSA-p4f5-76q4-ffq7](https://github.com/advisories/GHSA-p4f5-76q4-ffq7)) | Go 1.26.12, x/net 0.64.0 y Vite 8.1.7, con la misma autorización de cambio de versiones                                                     | 0 vulnerabilidades alcanzables y sin hallazgos HIGH |
| Trivy: 15 hallazgos (13 HIGH, 2 CRITICAL) en el binario de Goose v3.24.1, por `pgx` v5.7.1, `x/crypto` v0.31.0 y `x/text` v0.21.0                                                                           | Goose v3.24.1 se compila en un módulo temporal con `pgx` v5.10.0, `x/crypto` v0.58.0 y `x/text` v0.43.0 (ver `apps/api/Dockerfile.migrate`) | 0 en la imagen `migrate`                            |

El cambio en Goose se aparta del método de instalación del DAS (`go install` con su propio
`go.mod`). Se hizo así porque el DAS indica actualizar la dependencia cuando el hallazgo
tiene corrección disponible, en vez de registrar una excepción en `.trivyignore.yaml`.
Gitleaks, Hadolint y Dockle pasan con los umbrales configurados.

## Configuración administrada

1. SonarQube está en SonarQube Cloud (plan Free), con la organización `sebastianeytor`
   y el proyecto `Sebastianeytor_servicio-iva`. Los secretos `SONAR_HOST_URL`
   (`https://sonarcloud.io`) y `SONAR_TOKEN` están cargados en GitHub. El plan Free usa el
   Quality Gate "Sonar way", que no se puede personalizar y es más exigente que el DAS en
   cobertura de código nuevo.
2. `main` está protegida: exige un PR con una aprobación y los checks `calidad`,
   `seguridad` e `imagen`, sin excepciones para administradores.
3. Confirma el propietario de GitHub Packages y los accesos de los equipos consumidores.
   El manifiesto usa `@sebastianeytor/servicio-iva-ui`, derivado del remoto actual.
   Si el proyecto se transfiere a una organización, actualiza scope y `repository` del
   manifiesto. Habilita escritura de paquetes para el workflow y dale acceso a los
   paquetes existentes si ya están asociados a otro repositorio. Para un repositorio
   de organización, carga `GITLEAKS_LICENSE` si Gitleaks Action lo requiere.
4. Habilita publicación en GHCR, publicación del paquete y creación de releases con
   `GITHUB_TOKEN`. El trabajo `publicar` usa OIDC de GitHub Actions para Cosign. Los
   equipos que instalan el paquete necesitan acceso de lectura en GitHub Packages.

## Entrega versionada

Sube una etiqueta con la versión del manifiesto `apps/web/paquete/package.json`, por
ejemplo `v0.1.0`, sobre el commit correspondiente de `main`. La propiedad
`versionContrato` debe coincidir con `info.version` del contrato OpenAPI.

El workflow verifica el mismo commit, empaqueta el UI y guarda las imágenes comprobadas
de `api` y `migrate` para `linux/amd64` y `linux/arm64`. La prueba de Compose usa las
imágenes `amd64` y la web privada. Los SBOM CycloneDX se generan por imagen y plataforma.
El trabajo de publicación verifica las sumas e identificadores de imagen antes de subir
los archivos ya construidos. Los índices multi-arquitectura se publican en
`ghcr.io/<propietario>/servicio-iva-api:<sha>` y `servicio-iva-migrate:<sha>`. El SHA corto
tiene siete caracteres. Las referencias `-amd64` y `-arm64` sirven de origen al índice.

Cosign firma los índices por digest. La release lleva las notas de GitHub, el contrato,
el paquete UI, los SBOM, la referencia de cada imagen, el commit y las sumas firmadas en
`entrega.sigstore.json`. La web de demostración sigue disponible para desarrollo con
`pnpm dev` y para pruebas con `docker compose up`.

Después de configurar GitHub, verifica una corrida de PR con los tres checks y una corrida
de etiqueta. Comprueba la descarga del paquete, ambas plataformas en GHCR, los recursos de
la release y la verificación de la firma con la identidad del workflow.

## Límites de la entrega actual

La imagen `migrate` conecta con PostgreSQL y prepara el historial de Goose. El equipo
aún debe acordar las primeras tablas de IVA para versionar migraciones y preparar el
seed persistente. El perfil `dev` activa Mailpit y la prueba de imágenes comprueba una
descarga XLSX por el proxy. Consulta los [pendientes funcionales](pendientes-funcionales.md)
para los acuerdos sobre ventas, persistencia y autenticación.

El Hito 0 requiere el pipeline aprobado en `main`, el proyecto y Quality Gate de SonarQube
activos y evidencia de la protección de rama. Agrega a la entrega los enlaces a la
corrida aprobada en `main` y al proyecto SonarQube. Los resultados locales se pueden
usar al revisar el PR.

## Cambios incompatibles aceptados del contrato

`scripts/compatibilidad-openapi.sh` compara el contrato con el de la rama base usando oasdiff y
falla ante cualquier cambio incompatible. En el Hito 2 hay uno intencional: `GET /api/periodos-iva`
y `GET /api/periodos-iva/exportaciones` dejan de aceptar acceso anónimo y exigen la sesión de
Identidad (cookie `sesion` o Bearer), como pide la rúbrica. Ese cambio queda listado en
`contracts/cambios-incompatibles-aceptados.txt`, y cualquier otro cambio incompatible sigue
haciendo fallar el pipeline. La versión del contrato sube de 0.1.0 a 0.2.0.
