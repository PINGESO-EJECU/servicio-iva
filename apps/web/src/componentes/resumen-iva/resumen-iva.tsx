import { useId } from "react"
import type { PeriodoIVA } from "./resumen-iva.api"
import { useResumenIVA } from "./use-resumen-iva"
import "./resumen-iva.css"

interface PropiedadesResumenIVA {
  urlBaseApi: string
  datosSimulados?: boolean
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
}: PropiedadesResumenIVA) {
  const estado = useResumenIVA(urlBaseApi)
  const idTitulo = useId()
  const idExportacion = useId()

  return (
    <section className="resumen-iva" aria-labelledby={idTitulo}>
      <header className="resumen-iva__cabecera">
        <div>
          {datosSimulados && <p className="resumen-iva__simulacion">Datos simulados</p>}
          <h1 id={idTitulo}>Resumen de IVA</h1>
        </div>
        <div className="resumen-iva__exportacion">
          <button type="button" disabled aria-describedby={idExportacion}>
            Exportar a Excel
          </button>
          <p id={idExportacion}>Exportación pendiente</p>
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
