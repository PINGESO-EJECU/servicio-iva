# Ciclo de ventas, IVA y auditoría

## Acceso

- Sin sesión → 401: Falta la sesión: inicia sesión en Identidad
- Auditor intenta registrar → 403: No tienes el permiso iva:operar

## Registro e idempotencia

- Operador registra A → 201: venta A, período 2026-09, total 11990, neto 10076, IVA 1914, vigente, repetida=false.
- Reintento con la misma clave → 201: venta A, período 2026-09, total 11990, neto 10076, IVA 1914, vigente, repetida=true.
- Misma clave con otro total → 422: la Idempotency-Key ya se usó con otra solicitud
- Otra clave para la misma venta → 409: la venta ya está registrada
- Borde de mes: 1 oct 02:30 UTC es 30 sep en Chile → 201: venta B, período 2026-09, total 23980, neto 20151, IVA 3829, vigente, repetida=false.
- Operador registra C en octubre → 201: venta C, período 2026-10, total 1190, neto 1000, IVA 190, vigente, repetida=false.

## Validaciones

- Sin Idempotency-Key → 422: validation failed (header.Idempotency-Key)
- Total cero → 422: validation failed (body.total)
- Fecha futura → 422: la fecha de la venta no puede estar en el futuro
- ventaId que no es UUID → 422: validation failed (body.ventaId)

## IVA mensual antes de anular

- 2026-09: neto 30227, IVA 5743, total 35970, acumulado 5743.
- 2026-10: neto 1000, IVA 190, total 1190, acumulado 5933.

## Anulación

- Operador anula C → 200: venta C anulada.
- Anular C otra vez → 200: venta C anulada.
- Auditor consulta C → 200: anulada.
- Consultar una venta inexistente → 404.
- Auditor intenta anular → 403.
- Anular una venta inexistente → 404.

## IVA mensual después de anular

- 2026-09: neto 30227, IVA 5743, total 35970, acumulado 5743.

## Solicitudes simultáneas con la misma clave

- 8 solicitudes → 1 nueva y 7 repetidas.
- 2026-09: neto 30227, IVA 5743, total 35970, acumulado 5743.
- 2026-11: neto 5034, IVA 956, total 5990, acumulado 6699.

## Auditoría en PostgreSQL

- Filas guardadas para la venta D: 1.
- venta.registrada de venta A, por el operador: true, request id e2e-operador-registra-a.
- venta.registrada de venta B, por el operador: true, request id e2e-borde-de-mes-1-oct-02-30-utc-es-30-sep-en-chile.
- venta.registrada de venta C, por el operador: true, request id e2e-operador-registra-c-en-octubre.
- venta.anulada de venta C, por el operador: true, request id e2e-anular.
- venta.registrada de venta D, por el operador: true, request id e2e-simultanea.
- Un UPDATE sobre auditoria es rechazado por la base.
