# Pendientes funcionales del servicio de IVA

`Ideas.pdf` marca la dependencia de IVA y exportación (Grupo 7) con el paquete de trabajo
4, **Registro de venta**, a cargo del **Grupo 9**. El Grupo 4 desarrolla **Historial e
inventario**, un paquete distinto. La sesión la emite **Identidad** (Grupo 6, base técnica).

| Función                      | Estado (Hito 2)                                                                                                                                                       | Pendiente                                                                                                                 |
| ---------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| Integración con ventas       | `POST /api/ventas-iva/sincronizacion` consume `GET /api/ventas` del Grupo 9 según `contracts/externos/registro-ventas.yaml`. Se prueba contra su simulador            | Probar contra su API real (URL interna y cuentas con `ventas:consultar`). Acordar cómo nos avisan un `DELETE` (anulación) |
| Persistencia de IVA          | PostgreSQL con migraciones Goose: `ventas_iva`, `idempotencia` y `auditoria`. Ningún endpoint usa datos simulados                                                     | Consultas con sqlc (hoy son SQL a mano con pgx en `internal/store`)                                                       |
| Autenticación y autorización | JWT EdDSA validado contra `AUTH_JWKS_URL`, permisos `iva:consultar`, `iva:exportar` e `iva:operar` y matriz probada en `acceso_test.go`. Llave de prueba: `token-dev` | Que Identidad agregue los permisos `iva:*` a sus roles y la audiencia `iva`. Luego apuntar `AUTH_JWKS_URL` a su servicio  |
| Exportación a Excel          | Descarga los períodos de PostgreSQL con el permiso `iva:exportar`                                                                                                     | Validar el formato con el cliente                                                                                         |
