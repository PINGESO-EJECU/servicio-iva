# Demo del Hito 2

Guía para mostrar en Windows (PowerShell) la persistencia en PostgreSQL, la sesión JWT con
permisos, la idempotencia, los errores manejados y la auditoría. Los cuerpos JSON están en
`docs/demo/` para evitar problemas de comillas en PowerShell. Usa siempre `curl.exe`, no `curl`.

## 1. Identidad de prueba

Mientras Identidad (Grupo 6) no tenga los permisos `iva:*`, usamos su sustituto local. En una
terminal aparte, que debe quedar abierta:

```powershell
cd C:\Users\sebas\Desktop\IVA\servicio-iva\apps\api
go run ./cmd/token-dev
```

Imprime un token por rol. Si Windows pregunta por el firewall, permite **redes privadas** (el
backend en Docker consulta el JWKS en el puerto 5199 de tu PC). Copia los tokens en la terminal
principal:

```powershell
$OPERADOR = "pega-aqui-el-token-de-OPERADOR"
$AUDITOR  = "pega-aqui-el-token-de-AUDITOR"
```

Los tokens se invalidan al cerrar `token-dev`: si lo reinicias, vuelve a copiarlos.

## 2. Levantar el stack

En `.env` deben estar `AUTH_JWKS_URL=http://host.docker.internal:5199/.well-known/jwks.json` y
`AUTH_AUDIENCE=iva`.

```powershell
cd C:\Users\sebas\Desktop\IVA\servicio-iva
docker compose up -d --build
docker compose ps -a
```

`migrate` termina con `Exited (0)` después de aplicar `00001_esquema_iva.sql`. La documentación
interactiva queda en http://127.0.0.1:5171/api/docs.

```powershell
$API = "http://127.0.0.1:5171"
```

## 3. Autenticación y autorización

```powershell
curl.exe -s -i "$API/api/periodos-iva"                                              # 401 sin sesión
curl.exe -s -i -H "Authorization: Bearer $AUDITOR" "$API/api/periodos-iva"           # 200
curl.exe -s -i -H "Authorization: Bearer $OPERADOR" "$API/api/periodos-iva/exportaciones"  # 403: falta iva:exportar
curl.exe -s -i -H "Authorization: Bearer $($AUDITOR)x" "$API/api/periodos-iva"       # 401: firma alterada
```

Los errores salen como `application/problem+json` (RFC 9457).

## 4. Registrar ventas con Idempotency-Key

```powershell
curl.exe -s -i -X POST "$API/api/ventas-iva" -H "Authorization: Bearer $OPERADOR" `
  -H "Content-Type: application/json" -H "Idempotency-Key: demo-a" --data-binary "@docs/demo/venta-a.json"
```

Devuelve 201 con neto 10.076 e IVA 1.914, e `Idempotent-Replayed: false`. Repite el mismo comando:
vuelve 201 con `Idempotent-Replayed: true` y la venta no se duplica.

```powershell
# Misma clave, otro cuerpo → 422
curl.exe -s -i -X POST "$API/api/ventas-iva" -H "Authorization: Bearer $OPERADOR" `
  -H "Content-Type: application/json" -H "Idempotency-Key: demo-a" --data-binary "@docs/demo/venta-a-otro-total.json"
# Otra clave, misma venta → 409
curl.exe -s -i -X POST "$API/api/ventas-iva" -H "Authorization: Bearer $OPERADOR" `
  -H "Content-Type: application/json" -H "Idempotency-Key: demo-a2" --data-binary "@docs/demo/venta-a.json"
# Borde de mes: 1 dic 02:30 UTC es 30 nov 23:30 en Chile → período 2026-11
curl.exe -s -i -X POST "$API/api/ventas-iva" -H "Authorization: Bearer $OPERADOR" `
  -H "Content-Type: application/json" -H "Idempotency-Key: demo-b" --data-binary "@docs/demo/venta-borde-de-mes.json"
# El auditor no puede registrar → 403
curl.exe -s -i -X POST "$API/api/ventas-iva" -H "Authorization: Bearer $AUDITOR" `
  -H "Content-Type: application/json" -H "Idempotency-Key: demo-c" --data-binary "@docs/demo/venta-a.json"
```

## 5. IVA mensual, anulación y Excel

```powershell
curl.exe -s -H "Authorization: Bearer $AUDITOR" "$API/api/periodos-iva"
curl.exe -s -i -X POST "$API/api/ventas-iva/6b1f0c1e-1a2b-4c3d-8e4f-0000000000a1/anulacion" `
  -H "Authorization: Bearer $OPERADOR" -H "Content-Type: application/json" --data-binary "@docs/demo/anulacion.json"
curl.exe -s -H "Authorization: Bearer $AUDITOR" "$API/api/periodos-iva"            # noviembre baja
curl.exe -s -H "Authorization: Bearer $AUDITOR" -o resumen-iva.xlsx "$API/api/periodos-iva/exportaciones"
```

## 5b. Consumir Registro de venta (Grupo 9) con su simulador

En otra terminal, que debe quedar abierta:

```powershell
cd C:\Users\sebas\Desktop\IVA\servicio-iva\apps\api
go run ./cmd/mock-ventas
```

En `.env` debe estar `VENTAS_URL=http://host.docker.internal:5198` (si lo cambias, `docker compose up -d`).

```powershell
curl.exe -s -i -X POST "$API/api/ventas-iva/sincronizacion" -H "Authorization: Bearer $OPERADOR"   # 200: 6 leídas, 5 nuevas, 1 omitida (rechazada)
curl.exe -s -i -X POST "$API/api/ventas-iva/sincronizacion" -H "Authorization: Bearer $OPERADOR"   # 200: 0 nuevas, 5 ya registradas
curl.exe -s -H "Authorization: Bearer $AUDITOR" "$API/api/periodos-iva"                             # octubre a diciembre
```

Si cierras `mock-ventas` y repites la sincronización, la API responde 503 "Registro de venta no responde".

## 6. Datos y auditoría en PostgreSQL

Cambia `iva` por los valores de `POSTGRES_USER` y `POSTGRES_DB` de tu `.env` si son otros.

```powershell
docker compose exec postgres psql -U iva -d iva -c "SELECT venta_id, periodo, total, neto, iva, estado FROM ventas_iva"
docker compose exec postgres psql -U iva -d iva -c "SELECT id, ocurrido_en, usuario_id, accion, request_id FROM auditoria ORDER BY id"
docker compose exec postgres psql -U iva -d iva -c "DELETE FROM auditoria"        # rechazado por el trigger
```

## 7. Logs por petición y falla controlada

```powershell
docker compose logs backend --tail 20         # un JSON por petición con request_id, estado y duración
docker compose stop postgres
curl.exe -s -i "$API/readyz"                  # 503 PostgreSQL no está disponible
docker compose start postgres
```

Para mostrar Identidad caída, cierra `token-dev`, reinicia el backend (`docker compose restart backend`)
y consulta con un token: la API responde 503 "Identidad no responde".

## 8. Apagar

```powershell
docker compose down
```
