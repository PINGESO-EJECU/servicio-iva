# CI y publicación del servicio de IVA

## Comprobación local

Usa Go 1.26.5, Node 22.22.0, pnpm 10.13.1 y Docker Compose. Los comandos parten de la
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

## Bloqueos de seguridad detectados localmente

- `pnpm audit --audit-level high` y Trivy del repositorio bloquean por un hallazgo
  HIGH en Vite 8.1.5 con corrección en 8.1.6. [Aviso GHSA-587h-7wmj-h5pm](https://github.com/advisories/GHSA-587h-7wmj-h5pm).
- `govulncheck` v1.9.0 indicó 18 vulnerabilidades alcanzables de la biblioteca estándar
  de Go 1.26.5. El informe incluye la lectura interna del XML de la planilla por Excelize.
  La API genera el libro a partir de los períodos del servicio. [Aviso GO-2026-6088](https://pkg.go.dev/vuln/GO-2026-6088).
- Trivy v0.76.1 encontró 12 HIGH en cada imagen de API y web escaneada. En cada
  imagen `migrate` encontró 25 HIGH y 2 CRITICAL en el binario de Goose v3.24.1,
  que incluye Go 1.26.5 y dependencias del módulo de Goose. Los hallazgos de imagen
  tienen corrección disponible.

Gitleaks, Hadolint y Dockle pasaron con los umbrales configurados. El grupo debe mantener
las versiones fijadas por el DAS y presentar los resultados de `govulncheck`,
`pnpm audit` y Trivy al jefe de proyecto para definir el procedimiento de cada control.
Si se aprueba una excepción de Trivy, el DAS pide registrar el CVE, el motivo y la
fecha de revisión en `.trivyignore.yaml`.

## Configuración administrada

1. Solicita un proyecto SonarQube para `servicio-iva` y una URL accesible desde los
   runners de GitHub. El administrador carga la URL y el token de análisis como los
   secretos `SONAR_HOST_URL` y `SONAR_TOKEN`. Configura New Code y el Quality Gate del
   DAS con cobertura de al menos 60 %, duplicación bajo 3 %, cero bugs y vulnerabilidades
   nuevas y 100 % de puntos sensibles de seguridad revisados. Confirma que la instancia
   admite el análisis de PR que pide el curso.
2. Protege `main` con los checks `calidad`, `seguridad` e `imagen`, y exige un PR con una
   aprobación. Los PR desde forks carecen de acceso a secretos del repositorio. La
   validación de SonarQube informa esa falta de configuración y bloquea la corrida.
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
