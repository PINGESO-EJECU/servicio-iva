import { http, HttpResponse } from "msw"
import { setupWorker } from "msw/browser"
import {
  rutaExportacionIVA,
  rutaPeriodosIVA,
  tipoExcel,
} from "../componentes/resumen-iva/resumen-iva.api"
import { respuestaSimulada } from "./periodos-simulados"
import planillaSimulada from "./periodos-simulados.xlsx?inline"

const simulador = setupWorker(
  http.get(rutaPeriodosIVA, () => HttpResponse.json(respuestaSimulada)),
  http.get(rutaExportacionIVA, () => {
    const base64 = planillaSimulada.slice(planillaSimulada.indexOf(",") + 1)
    const bytes = Uint8Array.from(atob(base64), (letra) => letra.charCodeAt(0))
    return HttpResponse.arrayBuffer(bytes.buffer, {
      headers: {
        "Content-Type": tipoExcel,
        "Content-Disposition": 'attachment; filename="resumen-iva.xlsx"',
        "Cache-Control": "no-store",
      },
    })
  }),
)

export function iniciarMocks() {
  return simulador.start({
    onUnhandledRequest: "bypass",
    serviceWorker: { url: `${import.meta.env.BASE_URL}mockServiceWorker.js` },
  })
}
