# Sincronización con Registro de venta

## Con el simulador del Grupo 9

- Auditor sin iva:operar → 403: No tienes el permiso iva:operar
- Operador sincroniza → 200: leídas 6, nuevas 5, ya registradas 0, omitidas 1.
- Registro de venta recibió el token del operador y el mismo X-Request-Id.
- Repetir la sincronización → 200: leídas 6, nuevas 0, ya registradas 5, omitidas 1.
- 2026-10: neto 50076, IVA 9514, total 59590, acumulado 9514.
- 2026-11: neto 35034, IVA 6656, total 41690, acumulado 16170.
- 2026-12: neto 100000, IVA 19000, total 119000, acumulado 35170.

## Fallas del proveedor

- Registro de venta caído → 503: Registro de venta no responde
- Registro de venta rechaza la sesión → 502: Registro de venta rechazó la sesión
- Sin VENTAS_URL → 503: Registro de venta no está configurado

## Auditoría

- venta.sincronizada: 5.
- ventas.sincronizacion: 2.
