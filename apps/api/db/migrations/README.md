# Migraciones de IVA

Goose aplica estas migraciones antes de que arranque la API (servicio `migrate` de Compose).

| Migración                 | Qué crea                                                                                           |
| ------------------------- | -------------------------------------------------------------------------------------------------- |
| `00001_esquema_iva.sql`   | `ventas_iva` (ventas con neto e IVA calculados), `idempotencia` y `auditoria` (solo inserciones)    |

Para crear una nueva, agrega `0000N_descripcion.sql` con sus secciones `-- +goose Up` y
`-- +goose Down`. Nunca edites una migración que ya llegó a `main`.
