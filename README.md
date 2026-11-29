# servicio-iva

## Demostración del Resumen de IVA

La página muestra las ventas netas, el IVA débito y el total de cada mes en pesos
chilenos. La API y el mock de Vite comparten `apps/api/internal/service/periodos-simulados.json`.
El botón **Exportar a Excel** descarga `resumen-iva.xlsx` con las cuatro columnas de la
tabla. La planilla guarda los meses como `AAAA-MM` y los montos como números en pesos sin
decimales.

### Ejecutar en Docker

En un clon nuevo copia `.env.example` a `.env` y completa `POSTGRES_PASSWORD`. La URL
local de PostgreSQL toma esa clave. Si reutilizas un volumen, usa las credenciales con
las que se creó. Para una clave nueva puedes usar `openssl rand -hex 24`.

```sh
docker compose up -d --build --wait
```

Compose espera a PostgreSQL, ejecuta Goose y luego arranca Go y el servidor web. Abre la
[web local](http://127.0.0.1:5170/). El servidor Go de la web reenvía `/api` al backend
por el mismo origen. Puedes revisar el backend en [la documentación de la API](http://127.0.0.1:5171/api/docs).
Si ejecutaste `pnpm dev`, detén Vite con `Ctrl+C` antes de iniciar Compose para liberar
el puerto 5170.
En esta entrega Goose prepara su historial de versiones. Las migraciones de dominio
dependen del esquema que acuerde el equipo.

Para iniciar también Mailpit en el perfil de desarrollo, ejecuta lo siguiente.

```sh
docker compose --profile dev up -d --build --wait
```

Mailpit está disponible en [127.0.0.1:8025](http://127.0.0.1:8025/). El seed persistente
se podrá implementar cuando el equipo defina las tablas de IVA.

Para comprobar el arranque y pedir el Excel de octubre a noviembre a través del servidor
web, ejecuta lo siguiente.

```sh
curl --fail http://127.0.0.1:5171/healthz
curl --fail http://127.0.0.1:5171/readyz
curl --fail http://127.0.0.1:5170/healthz
curl --fail --get http://127.0.0.1:5170/api/periodos-iva/exportaciones \
  --data-urlencode desde=2026-10 --data-urlencode hasta=2026-11 \
  --output resumen-iva.xlsx
```

### Ejecutar en Ubuntu

Si necesitas instalar `nvm` por primera vez, ejecuta este comando.

```sh
git clone --depth 1 --branch v0.40.4 https://github.com/nvm-sh/nvm.git "$HOME/.nvm"
```

Abre una terminal Bash en la raíz del repositorio y ejecuta lo siguiente.

```sh
source "$HOME/.nvm/nvm.sh"
nvm install
corepack enable pnpm
corepack install
pnpm install --frozen-lockfile
pnpm dev
```

`nvm install` instala y activa el Node de `.nvmrc` (22.22.0). Corepack habilita `pnpm` y
descarga la versión fijada en `package.json` (10.13.1). `pnpm install --frozen-lockfile`
instala las dependencias registradas en el lockfile. `pnpm dev` inicia Vite en
<http://127.0.0.1:5170/>.

### Editar y comprobar

- Los valores de la demostración están en `apps/api/internal/service/periodos-simulados.json`.
- El título visible, los encabezados y el botón se editan en
  `apps/web/src/componentes/resumen-iva/resumen-iva.tsx`. El título de la pestaña se
  configura en `apps/web/index.html`.
- `pnpm verify` revisa formato, reglas de frontend, gofmt, `go vet`, tipos y pruebas.
  También compila la demo y el paquete UI.
- `pnpm codegen` genera `contracts/openapi.yaml`, los tipos web y el XLSX sin filtros de la
  demo con el mismo generador del backend.
- `pnpm test:e2e:api` compila el servicio con cobertura, levanta PostgreSQL temporal y
  verifica los filtros y las celdas del XLSX contra los golden en `apps/api/e2e/testdata/`.
- `pnpm exec lefthook install` instala los hooks locales después de `pnpm install`.
  Los hooks usan Go y Gitleaks v8.30.1 disponibles en tu terminal.

En Vite, **Datos simulados · demo local** identifica la tabla y la descarga de muestra
servidas por MSW. `pnpm dev` funciona con Docker apagado. En Docker, **Datos simulados · API Go**
identifica respuestas del backend real, que todavía usa períodos simulados.
Para integrar el microcomponente usa las [instrucciones del paquete UI](apps/web/paquete/README.md).

## CI y entregas

- [GitHub Actions](https://github.com/Sebastianeytor/servicio-iva/actions/workflows/ci.yml)
- [Configuración del curso y pasos de publicación](docs/entrega.md)
- [Escenarios comprobados y modos de falla](docs/modos-de-falla.md)
- [Pendientes funcionales](docs/pendientes-funcionales.md)

## Evidencia del Hito 0

- [Pipeline aprobado en `main`](https://github.com/Sebastianeytor/servicio-iva/actions/runs/46286580619)
- [Proyecto en SonarQube Cloud](https://sonarcloud.io/project/overview?id=Sebastianeytor_servicio-iva)
- `main` protegida: PR obligatorio con una aprobación y checks `calidad`, `seguridad` e `imagen`.
