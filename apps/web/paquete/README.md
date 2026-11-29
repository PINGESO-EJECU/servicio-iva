# Resumen de IVA

Microcomponente de React 19.2.8 publicado en GitHub Packages. La versión de OpenAPI
consumida se declara en `versionContrato` del manifiesto y el contrato viaja en
`@sebastianeytor/servicio-iva-ui/openapi.yaml`.

```tsx
import { ResumenIVA } from "@sebastianeytor/servicio-iva-ui"
import "@sebastianeytor/servicio-iva-ui/estilos.css"

export function VistaIVA() {
  return <ResumenIVA urlBaseApi={window.location.origin} />
}
```

Configura la aplicación cliente para que `/api/periodos-iva` y
`/api/periodos-iva/exportaciones` lleguen al servicio de IVA. El botón descarga la
planilla que genera la API.
