import { useEffect, useRef, useState } from "react"
import { descargarExcelIVA } from "./resumen-iva.api.js"

type EstadoExportacion = "inactiva" | "descargando" | "iniciada" | "error"

function guardarArchivo(contenido: Blob, nombre: string) {
  const destino = URL.createObjectURL(contenido)
  const enlace = document.createElement("a")
  enlace.hidden = true
  enlace.href = destino
  enlace.download = nombre
  try {
    document.body.append(enlace)
    enlace.click()
  } finally {
    enlace.remove()
    setTimeout(URL.revokeObjectURL.bind(URL, destino), 1000)
  }
}

export function useExportacionIVA(urlBaseApi: string) {
  const activa = useRef<AbortController | null>(null)
  const [resultado, guardarResultado] = useState<{
    urlBaseApi: string
    estado: EstadoExportacion
  }>()

  useEffect(() => {
    return () => {
      activa.current?.abort()
      activa.current = null
    }
  }, [urlBaseApi])

  async function descargar() {
    if (activa.current) return
    const controlador = new AbortController()
    activa.current = controlador
    guardarResultado({ urlBaseApi, estado: "descargando" })

    try {
      const archivo = await descargarExcelIVA(urlBaseApi, controlador.signal)
      if (controlador.signal.aborted) return
      guardarArchivo(archivo.contenido, archivo.nombre)
      guardarResultado({ urlBaseApi, estado: "iniciada" })
    } catch {
      if (!controlador.signal.aborted) guardarResultado({ urlBaseApi, estado: "error" })
    } finally {
      if (activa.current === controlador) activa.current = null
    }
  }

  const estado = resultado?.urlBaseApi === urlBaseApi ? resultado.estado : "inactiva"
  return { estado, descargar }
}
