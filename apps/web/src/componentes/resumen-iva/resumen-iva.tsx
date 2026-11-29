import { useId } from "react"
import type { PeriodoIVA } from "./resumen-iva.api.js"
import { useResumenIVA } from "./use-resumen-iva.js"
import { useExportacionIVA } from "./use-exportacion-iva.js"

export interface PropiedadesResumenIVA {
  urlBaseApi: string
  datosSimulados?: boolean
  etiquetaSimulacion?: string
}

const mensajesExportacion = {
  inactiva: "",
  descargando: "Preparando el archivo Excel…",
  iniciada: "Descarga iniciada.",
  error: "No se pudo descargar el archivo Excel. Intenta nuevamente.",
}

const formatoPesos = new Intl.NumberFormat("es-CL", {
  style: "currency",
  currency: "CLP",
  maximumFractionDigits: 0,
})

const formatoMes = new Intl.DateTimeFormat("es-CL", { month: "long", timeZone: "UTC" })

function formatearMes(periodo: string) {
  const mes = formatoMes.format(new Date(`${periodo}-01T00:00:00Z`))
  return mes.charAt(0).toUpperCase() + mes.slice(1)
}

function TablaPeriodosIVA({ periodos }: { periodos: PeriodoIVA[] }) {
  return (
    <div
      className="resumen-iva__tabla"
      role="region"
      aria-label="Períodos de IVA"
      tabIndex={0}
    >
      <table>
        <caption>Montos en pesos chilenos (CLP)</caption>
        <thead>
          <tr>
            <th scope="col">Mes</th>
            <th scope="col">Ventas netas</th>
            <th scope="col">IVA débito</th>
            <th scope="col">Total</th>
          </tr>
        </thead>
        <tbody>
          {periodos.length === 0 && (
            <tr>
              <td colSpan={4}>No hay períodos de IVA para mostrar.</td>
            </tr>
          )}
          {periodos.map(({ periodo, neto, iva, total }) => (
            <tr key={periodo}>
              <th scope="row">
                <time dateTime={periodo}>
                  {formatearMes(periodo)} <span>{periodo.slice(0, 4)}</span>
                </time>
              </th>
              <td className="resumen-iva__monto">{formatoPesos.format(neto)}</td>
              <td className="resumen-iva__monto">{formatoPesos.format(iva)}</td>
              <td className="resumen-iva__monto resumen-iva__total">
                {formatoPesos.format(total)}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

export function ResumenIVA({
  urlBaseApi,
  datosSimulados = false,
  etiquetaSimulacion = "Datos simulados",
}: PropiedadesResumenIVA) {
  const estado = useResumenIVA(urlBaseApi)
  const exportacion = useExportacionIVA(urlBaseApi)
  const idTitulo = useId()
  const idExportacion = useId()
  const mensaje = mensajesExportacion[exportacion.estado]

  return (
    <section className="resumen-iva" aria-labelledby={idTitulo}>
      <header className="resumen-iva__cabecera">
        <div>
          {datosSimulados && (
            <p className="resumen-iva__simulacion">{etiquetaSimulacion}</p>
          )}
          <h1 id={idTitulo}>Resumen de IVA</h1>
        </div>
        <div className="resumen-iva__exportacion">
          <button
            type="button"
            disabled={exportacion.estado === "descargando"}
            aria-busy={exportacion.estado === "descargando"}
            aria-describedby={mensaje ? idExportacion : undefined}
            onClick={() => void exportacion.descargar()}
          >
            Exportar a Excel
          </button>
          {mensaje && (
            <p
              id={idExportacion}
              role={exportacion.estado === "error" ? "alert" : "status"}
            >
              {mensaje}
            </p>
          )}
        </div>
      </header>

      {estado.tipo === "cargando" && (
        <p className="resumen-iva__mensaje" role="status">
          Cargando los períodos de IVA…
        </p>
      )}
      {estado.tipo === "error" && (
        <p className="resumen-iva__mensaje" role="alert">
          No se pudieron cargar los períodos de IVA.
        </p>
      )}
      {estado.tipo === "listo" && <TablaPeriodosIVA periodos={estado.periodos} />}
    </section>
  )
}
