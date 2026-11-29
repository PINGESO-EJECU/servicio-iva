import crearCliente from "openapi-fetch"
import type { components, paths } from "../../api/schema.js"

export const rutaPeriodosIVA = "/api/periodos-iva"
export const rutaExportacionIVA = "/api/periodos-iva/exportaciones"
export const tipoExcel =
  "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" satisfies keyof paths[typeof rutaExportacionIVA]["get"]["responses"][200]["content"]

export type PeriodoIVA = components["schemas"]["PeriodoIVA"]
export type RespuestaPeriodosIVA =
  paths[typeof rutaPeriodosIVA]["get"]["responses"][200]["content"]["application/json"]

export async function listarPeriodosIVA(
  urlBaseApi: string,
  senal: AbortSignal,
): Promise<RespuestaPeriodosIVA> {
  const cliente = crearCliente<paths>({ baseUrl: urlBaseApi.replace(/\/$/, "") })
  const { data, response } = await cliente.GET(rutaPeriodosIVA, { signal: senal })

  if (!data) {
    throw new Error(
      `No se pudieron consultar los períodos de IVA (HTTP ${response.status})`,
    )
  }

  return data
}

export async function descargarExcelIVA(urlBaseApi: string, senal: AbortSignal) {
  const cliente = crearCliente<paths>({ baseUrl: urlBaseApi.replace(/\/$/, "") })
  const { data, response } = await cliente.GET(rutaExportacionIVA, {
    signal: senal,
    parseAs: "blob",
    headers: { Accept: `${tipoExcel}, application/problem+json` },
  })

  if (!data || data.size === 0 || data.type !== tipoExcel) {
    throw new Error(`No se recibió una planilla de IVA (HTTP ${response.status})`)
  }

  const disposicion = response.headers.get("Content-Disposition") ?? ""
  const nombre =
    /(?:^|;)\s*filename\s*=\s*"?([\w.-]+\.xlsx)"?(?:;|$)/i.exec(disposicion)?.[1] ??
    "resumen-iva.xlsx"
  return { contenido: data, nombre }
}
