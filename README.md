# servicio-iva

## Demostración del Resumen de IVA

La página muestra las ventas netas, el IVA débito y el total de cada mes en pesos
chilenos. Usa los datos simulados de `apps/api/internal/api/periodos.go` y funciona sin
levantar el backend ni los contenedores. El botón **Exportar a Excel** indica que la
exportación está pendiente.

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

- Los valores de la demostración están en `apps/web/src/mocks/periodos-simulados.ts`.
- El título visible, los encabezados y el botón se editan en
  `apps/web/src/componentes/resumen-iva/resumen-iva.tsx`. El título de la pestaña se
  configura en `apps/web/index.html`.
- `pnpm typecheck` revisa los tipos, `pnpm build` genera `apps/web/dist` y
  `pnpm format:check` comprueba el formato.

La app de demostración inicia Mock Service Worker antes de montar `ResumenIVA`. MSW
responde a `GET /api/periodos-iva` en el navegador. Para integrar el componente en otra
app, móntalo con la URL de la API en `urlBaseApi`. El cliente HTTP está en
`resumen-iva.api.ts` y `use-resumen-iva.ts` maneja el estado de la consulta.
