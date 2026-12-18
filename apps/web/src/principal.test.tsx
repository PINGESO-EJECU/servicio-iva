import type { ReactElement } from "react"
import { renderToString } from "react-dom/server"
import { afterEach, beforeEach, expect, it, vi } from "vitest"

const dobles = vi.hoisted(() => ({
  montar: vi.fn<(elemento: ReactElement) => void>(),
  iniciar: vi.fn(),
}))

vi.mock("react-dom/client", () => ({ createRoot: () => ({ render: dobles.montar }) }))
vi.mock("msw/browser", () => ({ setupWorker: () => ({ start: dobles.iniciar }) }))

beforeEach(() => {
  vi.resetModules()
  vi.clearAllMocks()
  dobles.montar.mockReset()
  dobles.iniciar.mockReset().mockResolvedValue(undefined)
  document.body.innerHTML = '<div id="raiz"></div>'
})

afterEach(() => {
  vi.clearAllMocks()
  vi.unstubAllEnvs()
  vi.restoreAllMocks()
  document.body.replaceChildren()
})

it("espera a MSW antes de montar la demo local", async () => {
  vi.stubEnv("MODE", "development")
  await import("./principal")
  await vi.waitFor(() => expect(dobles.montar).toHaveBeenCalledOnce())
  expect(dobles.iniciar).toHaveBeenCalledOnce()
  expect(dobles.iniciar.mock.invocationCallOrder[0]).toBeLessThan(
    dobles.montar.mock.invocationCallOrder[0],
  )
})

it("monta la página Docker para consultar su proxy sin iniciar MSW", async () => {
  vi.stubEnv("MODE", "docker")
  await import("./principal")
  expect(dobles.iniciar).not.toHaveBeenCalled()
  const [[pagina]] = dobles.montar.mock.calls
  expect(renderToString(pagina)).toContain("Resumen de IVA")
})

it("muestra un aviso cuando el trabajador de la demo falla", async () => {
  vi.stubEnv("MODE", "development")
  dobles.iniciar.mockRejectedValue(new Error("Sin trabajador de demo"))
  vi.spyOn(console, "error").mockImplementation(() => {})
  await import("./principal")
  await vi.waitFor(() => expect(dobles.montar).toHaveBeenCalledOnce())
  const [[pagina]] = dobles.montar.mock.calls
  expect(renderToString(pagina)).toContain("No se pudieron iniciar los datos simulados.")
})
