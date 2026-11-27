export interface PeriodoIVA {
  /** Mes en formato AAAA-MM. */
  periodo: string
  /** Ventas netas del mes, en pesos. */
  neto: number
  /** IVA débito del mes, en pesos. */
  iva: number
  /** Ventas del mes con IVA, en pesos. */
  total: number
  /** IVA acumulado del año hasta este mes, en pesos. */
  ivaAcumulado: number
}

export interface RespuestaPeriodosIVA {
  periodos: PeriodoIVA[]
}

export const rutaPeriodosIVA = "/api/periodos-iva"

export async function listarPeriodosIVA(
  urlBaseApi: string,
  senal: AbortSignal,
): Promise<RespuestaPeriodosIVA> {
  const url = `${urlBaseApi.replace(/\/$/, "")}${rutaPeriodosIVA}`
  const respuesta = await fetch(url, { signal: senal })

  if (!respuesta.ok) {
    throw new Error(
      `No se pudieron consultar los períodos de IVA (HTTP ${respuesta.status})`,
    )
  }

  return respuesta.json()
}
