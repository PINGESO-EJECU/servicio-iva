import { readdirSync, readFileSync } from "node:fs"
import { dirname, join, relative, resolve } from "node:path"
import ts from "typescript"

const raiz = resolve("src")
const bloqueados = new Set(["localStorage", "sessionStorage"])
let errores = 0

function* archivos(carpeta) {
  for (const entrada of readdirSync(carpeta, { withFileTypes: true })) {
    const ruta = join(carpeta, entrada.name)
    if (entrada.isDirectory()) yield* archivos(ruta)
    else if (/\.[jt]sx?$/.test(entrada.name) && !entrada.name.endsWith(".d.ts"))
      yield ruta
  }
}

function modulo(ruta) {
  return relative(raiz, ruta).match(/^((?:componentes|features)\/[^/.]+)(?:\/|$)/)?.[1]
}

for (const ruta of archivos(raiz)) {
  const fuente = ts.createSourceFile(
    ruta,
    readFileSync(ruta, "utf8"),
    ts.ScriptTarget.Latest,
  )
  const origen = modulo(ruta)
  const archivoApi = ruta.endsWith(".api.ts")

  function informar(nodo, mensaje) {
    const { line } = fuente.getLineAndCharacterOfPosition(nodo.getStart(fuente))
    console.error(`${relative(raiz, ruta)}:${line + 1} ${mensaje}`)
    errores++
  }

  function revisar(nodo) {
    let nombre
    if (ts.isIdentifier(nodo)) nombre = nodo.text
    if (
      ts.isElementAccessExpression(nodo) &&
      ts.isStringLiteral(nodo.argumentExpression)
    ) {
      nombre = nodo.argumentExpression.text
    }
    if (bloqueados.has(nombre)) informar(nodo, `${nombre} está prohibido por el DAS`)
    if (nombre === "fetch" && !archivoApi)
      informar(nodo, "fetch solo puede usarse desde archivos *.api.ts")

    let destino
    if (ts.isImportDeclaration(nodo) || ts.isExportDeclaration(nodo)) {
      destino = nodo.moduleSpecifier
    } else if (
      ts.isCallExpression(nodo) &&
      nodo.expression.kind === ts.SyntaxKind.ImportKeyword
    ) {
      destino = nodo.arguments[0]
    }

    if (
      origen &&
      destino &&
      ts.isStringLiteral(destino) &&
      destino.text.startsWith(".")
    ) {
      const otro = modulo(resolve(dirname(ruta), destino.text))
      if (otro && otro !== origen) informar(nodo, "importación entre microcomponentes")
    }

    ts.forEachChild(nodo, revisar)
  }

  revisar(fuente)
}

if (errores > 0) process.exitCode = 1
