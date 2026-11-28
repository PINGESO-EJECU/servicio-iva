import { copyFileSync, existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs"
import { join } from "node:path"

const paquete = JSON.parse(readFileSync("paquete/package.json", "utf8"))
const contrato = readFileSync("../../contracts/openapi.yaml", "utf8")
const info = contrato.match(/^info:\r?\n((?: {2}[^\n]*\n)+)/m)
const version = info?.[1].match(/^ {2}version: (\S+)/m)?.[1].replace(/^['"]|['"]$/g, "")

if (!version || version !== paquete.versionContrato) {
  throw new Error(
    "versionContrato del paquete debe coincidir con info.version de OpenAPI",
  )
}

const distribucion = "paquete/dist"
mkdirSync(join(distribucion, "tipos/api"), { recursive: true })
copyFileSync("src/api/schema.d.ts", join(distribucion, "tipos/api/schema.d.ts"))
copyFileSync("../../contracts/openapi.yaml", join(distribucion, "openapi.yaml"))
copyFileSync(
  "src/componentes/resumen-iva/resumen-iva.css",
  join(distribucion, "estilos.css"),
)
writeFileSync(join(distribucion, "tipos/estilos.d.ts"), "export {}\n")

for (const salida of Object.values(paquete.exports)) {
  const rutas = typeof salida === "string" ? [salida] : Object.values(salida)
  for (const ruta of rutas) {
    if (!existsSync(join("paquete", ruta))) throw new Error(`Falta exportar ${ruta}`)
  }
}
