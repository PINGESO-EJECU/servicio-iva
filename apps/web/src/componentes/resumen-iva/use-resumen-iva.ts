import { useEffect, useState } from "react"
import { listarPeriodosIVA, type PeriodoIVA } from "./resumen-iva.api"

type EstadoResumenIVA =
  { tipo: "cargando" } | { tipo: "listo"; periodos: PeriodoIVA[] } | { tipo: "error" }

export function useResumenIVA(urlBaseApi: string): EstadoResumenIVA {
  const [resultado, guardarResultado] = useState<{
    urlBaseApi: string
    estado: EstadoResumenIVA
  }>()

  useEffect(() => {
    const controlador = new AbortController()
    const senal = controlador.signal

    listarPeriodosIVA(urlBaseApi, senal)
      .then(({ periodos }) => {
        if (!senal.aborted) {
          guardarResultado({
            urlBaseApi,
            estado: { tipo: "listo", periodos: periodos ?? [] },
          })
        }
      })
      .catch(() => {
        if (!senal.aborted) {
          guardarResultado({ urlBaseApi, estado: { tipo: "error" } })
        }
      })

    return () => controlador.abort()
  }, [urlBaseApi])

  return resultado?.urlBaseApi === urlBaseApi ? resultado.estado : { tipo: "cargando" }
}
