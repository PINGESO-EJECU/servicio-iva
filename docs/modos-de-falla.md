# Modos de falla del servicio de IVA

## Comportamiento verificado en esta entrega

| Falla posible                                                                      | Control                                                                                             | Verificación                                                                                           |
| ---------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------ |
| Un filtro mal formado o un rango invertido llega al listado                        | Huma valida `AAAA-MM` y la API rechaza `desde > hasta` con un problema HTTP 422                     | El E2E envía meses inválidos y el rango invertido al binario real. Luego repite una consulta válida    |
| Un filtro pierde los extremos o altera el IVA acumulado                            | El listado incluye ambos extremos y conserva los importes de cada período                           | El E2E prueba filtros individuales, un límite exacto y un rango vacío, y compara un reporte golden     |
| El Excel cambia columnas, meses o importes                                         | La exportación usa la misma selección y escribe las cuatro columnas con importes numéricos en pesos | El E2E descarga el XLSX, abre la hoja y verifica encabezados, meses con año, importes y tipos de celda |
| Un filtro inválido descarga un archivo o un resultado vacío pierde los encabezados | La exportación comparte la validación de rango del listado y siempre crea una hoja válida           | El E2E prueba ambos filtros inválidos, el rango invertido y un rango válido vacío en el golden         |
| Un segundo clic duplica la consulta o falla la descarga                            | El botón mantiene una sola solicitud en curso y muestra el resultado o un mensaje de error          | Las pruebas web comprueban clics repetidos, una descarga y una respuesta de error                      |
| Cambia el resultado por la zona horaria                                            | Los períodos se comparan como meses `AAAA-MM`                                                       | El mismo escenario E2E corre en Santiago, UTC y Pacific/Auckland                                       |
| PostgreSQL deja de estar disponible                                                | `/readyz` comprueba la conexión con un tiempo límite. `/healthz` indica que el proceso está vivo    | El E2E usa PostgreSQL real y verifica la respuesta con y sin conexión                                  |
| La web pierde una ruta del SPA o devuelve HTML por un recurso faltante             | El servidor distingue los recursos estáticos, las rutas del SPA y `/api`                            | El E2E comprueba la página, la caché de un recurso, un recurso inexistente y la API a través del proxy |

Los archivos `periodos.golden.md` y `exportaciones.golden.md` en `apps/api/e2e/testdata/`
registran resultados sin fechas de calendario, puertos ni identificadores de ejecución. La [lista de pendientes
funcionales](pendientes-funcionales.md) describe las protecciones que requieren los
contratos y el esquema de los equipos.
