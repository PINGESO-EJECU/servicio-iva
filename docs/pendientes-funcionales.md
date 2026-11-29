# Pendientes funcionales del servicio de IVA

`Ideas.pdf` marca la dependencia de IVA y exportación (Grupo 7) con el paquete de trabajo
4, **Registro de venta**, a cargo del **Grupo 9**. El Grupo 4 desarrolla **Historial e
inventario**, un paquete distinto. El equipo debe confirmar con el Grupo 9 la URL interna,
el OpenAPI versionado y las reglas para ventas anuladas, fechas y montos en pesos.

| Función                      | Estado actual                                                                                                    | Acuerdo o implementación pendiente                                                                                                                                                                               |
| ---------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Integración con ventas       | La API y la demo usan períodos simulados                                                                         | Consumir el contrato de Registro de venta. Acordar el período contable y cómo se reflejan correcciones. Implementar timeout de 5 s, propagación de sesión y `X-Request-Id`, y pruebas de caída y datos inválidos |
| Persistencia de IVA          | PostgreSQL se usa para comprobar disponibilidad. Goose prepara el orden de arranque                              | Acordar qué datos posee este servicio, claves y reglas de acumulación. Crear las primeras migraciones de dominio, consultas sqlc y pruebas con datos persistidos                                                 |
| Autenticación y autorización | La API de demo responde las consultas de períodos                                                                | Confirmar con el equipo de identidad la URL JWKS, emisor, audiencia y permisos. Validar la cookie y probar la matriz de acceso para consulta y exportación                                                       |
| Exportación a Excel          | El botón descarga un XLSX con los períodos simulados. El E2E comprueba filtros, encabezados e importes numéricos | Validar el resultado con ventas reales y las reglas definitivas de IVA. Aplicar el permiso de exportación cuando se integre autenticación                                                                        |
