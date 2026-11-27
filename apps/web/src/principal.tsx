import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import { ResumenIVA } from "./componentes/resumen-iva/resumen-iva"
import "./demostracion.css"

const contenedor = document.getElementById("raiz")

if (!contenedor) {
  throw new Error("Falta el contenedor de la demostración")
}

const raiz = createRoot(contenedor)

async function montarDemostracion() {
  try {
    const { iniciarMocks } = await import("./mocks/navegador")
    await iniciarMocks()
    raiz.render(
      <StrictMode>
        <main className="demostracion">
          <ResumenIVA urlBaseApi={window.location.origin} datosSimulados />
        </main>
      </StrictMode>,
    )
  } catch (error) {
    console.error("No se pudieron iniciar los datos simulados", error)
    raiz.render(
      <main className="demostracion">
        <h1>Resumen de IVA</h1>
        <p role="alert">No se pudieron iniciar los datos simulados.</p>
      </main>,
    )
  }
}

void montarDemostracion()
