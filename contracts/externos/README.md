# Contratos de proveedores

| Proveedor                   | Contrato                                       | Qué usamos                                                             | Mock                                                                       |
| --------------------------- | ---------------------------------------------- | ---------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| Registro de venta (Grupo 9) | [`registro-ventas.yaml`](registro-ventas.yaml) | `GET /api/ventas` (`limite`, `desplazamiento`), con `ventas:consultar` | `apps/api/internal/clientes/ventas/simulador` y `go run ./cmd/mock-ventas` |
| Identidad (Grupo 6)         | `docs/contrato-jwt-jwks.md` de su repositorio  | JWKS en `/.well-known/jwks.json`, emisor `base-tecnica-grupo6`         | `go run ./cmd/token-dev` (llave de prueba en memoria)                      |

`registro-ventas.yaml` es una copia íntegra del contrato oficial del Grupo 9. Su commit de origen
queda en [`registro-ventas.origen.txt`](registro-ventas.origen.txt). Para actualizarlo, copia de
nuevo el archivo desde su repositorio y registra el commit.

## Cómo consumimos Registro de venta

`POST /api/ventas-iva/sincronizacion` recorre `GET /api/ventas` de 100 en 100. Reenvía el JWT del
usuario como `Authorization: Bearer` y el `X-Request-Id`, con un tiempo límite de 5 s por llamada.
Solo las ventas con `estado = confirmada` suman IVA. El total de una venta trae el IVA incluido.

El simulador responde las mismas rutas y campos del contrato, exige el Bearer y pagina como el
original. `simulador_test.go` comprueba que sus ventas tengan exactamente los campos que declara el
esquema `Venta` de `registro-ventas.yaml`, así que si el Grupo 9 cambia el contrato, la prueba falla.

Pendiente con el Grupo 9: que su `DELETE /api/ventas/{id}` nos avise (o que llamen a
`POST /api/ventas-iva/{id}/anulacion`), porque un borrado no aparece en el listado.
