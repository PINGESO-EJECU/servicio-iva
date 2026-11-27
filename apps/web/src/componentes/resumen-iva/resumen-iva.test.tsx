import { render, screen } from "@testing-library/react"
import { http, HttpResponse } from "msw"
import { setupServer } from "msw/node"
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest"
import { ResumenIVA } from "./resumen-iva"

const servidor = setupServer(
  http.get("http://127.0.0.1:5171/api/periodos-iva", () => {
    return HttpResponse.json({
      periodos: [
        {
          periodo: "2026-01",
          neto: 4200000,
          iva: 798000,
          total: 4998000,
          ivaAcumulado: 798000,
        },
      ],
    })
  }),
)

beforeAll(() => servidor.listen())
afterEach(() => servidor.resetHandlers())
afterAll(() => servidor.close())

describe("ResumenIVA", () => {
  it("muestra la tabla con montos en pesos y el estado de exportación pendiente", async () => {
    render(<ResumenIVA urlBaseApi="http://127.0.0.1:5171" />)

    // Verifica que la tabla cargó los datos del mock (formatea 4200000 en pesos)
    expect(await screen.findByText(/4\.200\.000/)).toBeTruthy()

    // Verifica el encabezado, el botón deshabilitado y el aviso pendiente
    expect(screen.getByRole("heading", { name: "Resumen de IVA" })).toBeTruthy()
    const boton = screen.getByRole("button", { name: "Exportar a Excel" })
    expect((boton as HTMLButtonElement).disabled).toBe(true)
    expect(screen.getByText("Exportación pendiente")).toBeTruthy()
  })
})
