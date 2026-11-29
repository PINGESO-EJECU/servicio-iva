import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react"
import { http, HttpResponse } from "msw"
import { setupServer } from "msw/node"
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest"
import { ResumenIVA } from "./resumen-iva"
import { rutaExportacionIVA, rutaPeriodosIVA, tipoExcel } from "./resumen-iva.api"

const baseApi = "http://127.0.0.1:5171"
const ruta = `${baseApi}${rutaPeriodosIVA}`
const rutaExcel = `${baseApi}${rutaExportacionIVA}`

const servidor = setupServer(
  http.get(ruta, () => {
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

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }))
afterEach(() => {
  cleanup()
  servidor.resetHandlers()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})
afterAll(() => servidor.close())

describe("ResumenIVA", () => {
  it("muestra la tabla con montos en pesos y permite exportar", async () => {
    render(<ResumenIVA urlBaseApi={baseApi} datosSimulados />)

    expect(screen.getByRole("status").textContent).toContain("Cargando")

    // Verifica que la tabla cargó los datos del mock (formatea 4200000 en pesos)
    expect(await screen.findByText(/4\.200\.000/)).toBeTruthy()

    expect(screen.getByRole("heading", { name: "Resumen de IVA" })).toBeTruthy()
    const boton = screen.getByRole<HTMLButtonElement>("button", {
      name: "Exportar a Excel",
    })
    expect(boton.disabled).toBe(false)
    expect(screen.getByText("Datos simulados")).toBeTruthy()
    expect(
      within(await screen.findByRole("table")).getAllByRole("columnheader"),
    ).toHaveLength(4)
  })

  it("inicia una descarga con el nombre de la API y evita solicitudes duplicadas", async () => {
    let solicitudes = 0
    let responder = () => {}
    const espera = new Promise<void>((resolver) => {
      responder = resolver
    })
    servidor.use(
      http.get(rutaExcel, async () => {
        solicitudes++
        await espera
        return HttpResponse.arrayBuffer(new Uint8Array([80, 75]).buffer, {
          headers: {
            "Content-Type": tipoExcel,
            "Content-Disposition": 'attachment; filename="iva-prueba.xlsx"',
          },
        })
      }),
    )
    const crearURL = vi.fn(() => "blob:planilla-prueba")
    vi.stubGlobal(
      "URL",
      Object.assign(class extends URL {}, {
        createObjectURL: crearURL,
        revokeObjectURL: vi.fn(),
      }),
    )
    const archivo = vi.fn()
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (
      this: HTMLAnchorElement,
    ) {
      archivo(this.download)
    })

    render(<ResumenIVA urlBaseApi={baseApi} />)
    await screen.findByRole("table")
    const boton = screen.getByRole<HTMLButtonElement>("button", {
      name: "Exportar a Excel",
    })
    act(() => {
      fireEvent.click(boton)
      fireEvent.click(boton)
    })
    expect(boton.disabled).toBe(true)
    expect(screen.getByRole("status").textContent).toContain("Preparando")
    responder()

    await screen.findByText("Descarga iniciada.")
    expect(solicitudes).toBe(1)
    expect(crearURL).toHaveBeenCalledOnce()
    expect(archivo).toHaveBeenCalledExactlyOnceWith("iva-prueba.xlsx")
    expect(boton.disabled).toBe(false)
  })

  it("muestra el error de descarga y deja volver a intentar", async () => {
    servidor.use(http.get(rutaExcel, () => HttpResponse.json({}, { status: 500 })))
    render(<ResumenIVA urlBaseApi={baseApi} />)
    await screen.findByRole("table")
    const boton = screen.getByRole<HTMLButtonElement>("button", {
      name: "Exportar a Excel",
    })
    fireEvent.click(boton)
    expect((await screen.findByRole("alert")).textContent).toContain("Intenta nuevamente")
    expect(boton.disabled).toBe(false)
  })

  it("muestra una tabla vacía cuando no hay períodos", async () => {
    servidor.use(http.get(ruta, () => HttpResponse.json({ periodos: [] })))
    render(<ResumenIVA urlBaseApi={baseApi} />)
    expect(await screen.findByText("No hay períodos de IVA para mostrar.")).toBeTruthy()
  })

  it("muestra el error de una nueva API después de cargar la anterior", async () => {
    const alternativa = "http://127.0.0.1:5172"
    servidor.use(
      http.get(`${alternativa}${rutaPeriodosIVA}`, () =>
        HttpResponse.json({}, { status: 503 }),
      ),
    )
    const vista = render(<ResumenIVA urlBaseApi={baseApi} />)
    expect(await screen.findByText(/4\.200\.000/)).toBeTruthy()
    vista.rerender(<ResumenIVA urlBaseApi={alternativa} />)
    expect(screen.getByRole("status").textContent).toContain("Cargando")
    expect((await screen.findByRole("alert")).textContent).toContain(
      "No se pudieron cargar",
    )
    expect(screen.queryByRole("table")).toBeNull()
  })
})
