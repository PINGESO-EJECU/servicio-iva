import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import { ResumenIVA } from "./componentes/resumen-iva/resumen-iva"
import "./componentes/resumen-iva/resumen-iva.css"
import "./demostracion.css"

const contenedor = document.getElementById("raiz")

if (!contenedor) {
  throw new Error("Falta el contenedor de la demostración")
}

const raiz = createRoot(contenedor)

async function montarDemostracion() {
  const demoLocal = import.meta.env.MODE !== "docker"
  try {
    if (demoLocal) {
      const { iniciarMocks } = await import("./mocks/navegador")
      await iniciarMocks()
    }
    raiz.render(
      <StrictMode>
        <main className="demostracion">
          <ResumenIVA
            urlBaseApi={window.location.origin}
            datosSimulados
            etiquetaSimulacion={
              demoLocal ? "Datos simulados · demo local" : "Datos simulados · API Go"
            }
          />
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
