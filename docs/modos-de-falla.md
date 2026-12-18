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
| Alguien llama a la API sin sesión, con un token alterado, vencido, de otro emisor o de otra audiencia | `auth.Verificador` valida la firma EdDSA con el JWKS de Identidad, `iss`, `exp`, `aud` y `sub`. Responde 401 problem+json con `WWW-Authenticate` | `acceso_test.go` prueba los cinco endpoints con cada caso. El E2E y `pruebas-compose.sh` comprueban el 401 en el binario y en las imágenes |
| Un rol sin permiso consulta, exporta, registra o anula | Cada endpoint exige su permiso (`iva:consultar`, `iva:exportar`, `iva:operar`) antes de leer la entrada y responde 403 | La matriz de `acceso_test.go` cruza endpoints y roles. Un test falla si un endpoint de `/api` no declara seguridad |
| Identidad (JWKS) no responde | El verificador responde 503 y no reintenta más de una vez cada 10 s. Las llaves leídas quedan en memoria | `TestIdentidadCaidaDevuelve503` y las pruebas de `auth` |
| Un reintento de red registra dos veces la misma venta | `Idempotency-Key` obligatoria. La clave, la venta y la auditoría se guardan en una transacción. Un reintento devuelve la respuesta guardada con `Idempotent-Replayed: true` | El E2E repite la solicitud, cambia el cuerpo con la misma clave (422), usa otra clave (409) y envía 8 solicitudes simultáneas: queda una sola venta |
| Una venta de fin de mes cae en el mes equivocado | El período se calcula siempre en America/Santiago, sin depender de `TZ` | `TestPeriodoEnHoraDeChile` y el E2E con una venta del 1 de octubre 02:30 UTC, que queda en septiembre |
| El redondeo descuadra neto e IVA | Cálculo con enteros: neto = round(total/1,19), IVA = total − neto. La base exige `neto + iva = total` | `TestCalcularIVA` y el golden `ventas.golden.md` |
| Una venta anulada sigue sumando IVA | El resumen solo suma ventas `vigente`. Anular dos veces no cambia nada ni duplica la auditoría | El E2E compara el IVA mensual antes y después de anular |
| Alguien altera la auditoría | Un trigger rechaza `UPDATE` y `DELETE` sobre `auditoria`. Cada fila guarda usuario, acción y `X-Request-Id` | El E2E intenta un `UPDATE` y lista las filas de auditoría en el golden |
| No se puede seguir una petición entre servicios | Cada respuesta lleva `X-Request-Id` (se reutiliza el recibido si es seguro). Un log JSON por petición, sin query ni cookies | `registro_test.go` y el E2E a través del proxy web |

Los archivos `periodos.golden.md`, `exportaciones.golden.md` y `ventas.golden.md` en `apps/api/e2e/testdata/`
registran resultados sin fechas de calendario, puertos ni identificadores de ejecución. La [lista de pendientes
funcionales](pendientes-funcionales.md) describe las protecciones que requieren los
contratos y el esquema de los equipos.

## Cómo comprobar que una protección se prueba de verdad

Borra la línea `Middlewares: protegido(...)` de cualquier endpoint (por ejemplo en
`internal/api/exportaciones.go`) y ejecuta `pnpm test:api`: `TestMatrizDeAcceso` y
`TestTodoEndpointDeclaraSeguridad` fallan. Con la de `registrar-venta-iva`, también falla
`TestCicloDeVentas` en `pnpm test:e2e:api` (devuelve 201 donde se espera 401).
