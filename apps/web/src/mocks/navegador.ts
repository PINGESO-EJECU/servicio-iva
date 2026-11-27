import { http, HttpResponse } from "msw"
import { setupWorker } from "msw/browser"
import { rutaPeriodosIVA } from "../componentes/resumen-iva/resumen-iva.api"
import { respuestaSimulada } from "./periodos-simulados"

const simulador = setupWorker(
  http.get(rutaPeriodosIVA, () => HttpResponse.json(respuestaSimulada)),
)

export function iniciarMocks() {
  return simulador.start({
    onUnhandledRequest: "bypass",
    serviceWorker: { url: `${import.meta.env.BASE_URL}mockServiceWorker.js` },
  })
}
