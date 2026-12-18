//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
)

var actualizarGolden = flag.Bool("actualizar", false, "reescribe los archivos golden con el resultado actual")

const rutaVentas = "/api/ventas-iva"

var noAlfanumerico = regexp.MustCompile(`[^a-z0-9]+`)

// Etiquetas estables para que el golden no dependa de identificadores.
var etiquetasVenta = map[string]string{
	"6b1f0c1e-1a2b-4c3d-8e4f-000000000001": "venta A",
	"6b1f0c1e-1a2b-4c3d-8e4f-000000000002": "venta B",
	"6b1f0c1e-1a2b-4c3d-8e4f-000000000003": "venta C",
	"6b1f0c1e-1a2b-4c3d-8e4f-000000000004": "venta D",
}

func cuerpoVenta(letra, fecha string, total int64) string {
	return fmt.Sprintf(`{"ventaId":"6b1f0c1e-1a2b-4c3d-8e4f-00000000000%s","fecha":"%s","total":%d}`, letra, fecha, total)
}

type ventaRespuesta struct {
	VentaID, Periodo, Estado string
	Total, Neto, IVA         int64
}

// TestCicloDeVentas es el escenario medio/alto del Hito 2: registra ventas con
// Idempotency-Key, prueba reintentos, duplicados, el borde de mes en hora de Chile, una anulación,
// el IVA mensual resultante, solicitudes simultáneas y la auditoría en PostgreSQL.
func TestCicloDeVentas(t *testing.T) {
	baseDatos := variable(t, "TEST_DATABASE_URL")
	prepararBase(t, baseDatos)
	ident := prepararIdentidad(t)
	api := arrancarAPI(t, "UTC", "test", baseDatos, ident.URL)
	operador, auditor := ident.token("operador"), ident.token("auditor")
	var r strings.Builder
	fmt.Fprintln(&r, "# Ciclo de ventas, IVA y auditoría")

	registrar := func(paso, token, clave, cuerpo string, codigo int) (ventaRespuesta, http.Header) {
		t.Helper()
		cabeceras := map[string]string{"X-Request-Id": "e2e-" + strings.Trim(noAlfanumerico.ReplaceAllString(strings.ToLower(paso), "-"), "-")}
		if clave != "" {
			cabeceras["Idempotency-Key"] = clave
		}
		datos, h := pedir(t, http.MethodPost, api+rutaVentas, token, cuerpo, cabeceras, codigo)
		var v ventaRespuesta
		if codigo < 300 {
			if err := json.Unmarshal(datos, &v); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&r, "- %s → %d: %s, período %s, total %d, neto %d, IVA %d, %s, repetida=%s.\n", paso, codigo,
				etiquetasVenta[v.VentaID], v.Periodo, v.Total, v.Neto, v.IVA, v.Estado, h.Get("Idempotent-Replayed"))
		} else {
			comprobarProblema(t, datos, h, codigo, "")
			var p struct {
				Detail string
				Errors []struct{ Location string }
			}
			_ = json.Unmarshal(datos, &p)
			detalle := p.Detail
			if len(p.Errors) > 0 {
				detalle += " (" + p.Errors[0].Location + ")"
			}
			fmt.Fprintf(&r, "- %s → %d: %s\n", paso, codigo, detalle)
		}
		return v, h
	}

	fmt.Fprint(&r, "\n## Acceso\n\n")
	registrar("Sin sesión", "", "k-a", cuerpoVenta("1", "2026-09-15T12:00:00-03:00", 11990), http.StatusUnauthorized)
	registrar("Auditor intenta registrar", auditor, "k-a", cuerpoVenta("1", "2026-09-15T12:00:00-03:00", 11990), http.StatusForbidden)

	fmt.Fprint(&r, "\n## Registro e idempotencia\n\n")
	a, _ := registrar("Operador registra A", operador, "k-a", cuerpoVenta("1", "2026-09-15T12:00:00-03:00", 11990), http.StatusCreated)
	repetida, _ := registrar("Reintento con la misma clave", operador, "k-a", cuerpoVenta("1", "2026-09-15T12:00:00-03:00", 11990), http.StatusCreated)
	if repetida != a {
		t.Fatalf("el reintento devolvió otra respuesta: %+v / %+v", repetida, a)
	}
	registrar("Misma clave con otro total", operador, "k-a", cuerpoVenta("1", "2026-09-15T12:00:00-03:00", 99990), http.StatusUnprocessableEntity)
	registrar("Otra clave para la misma venta", operador, "k-a2", cuerpoVenta("1", "2026-09-15T12:00:00-03:00", 11990), http.StatusConflict)
	registrar("Borde de mes: 1 oct 02:30 UTC es 30 sep en Chile", operador, "k-b", cuerpoVenta("2", "2026-10-01T02:30:00Z", 23980), http.StatusCreated)
	registrar("Operador registra C en octubre", operador, "k-c", cuerpoVenta("3", "2026-10-10T10:00:00-03:00", 1190), http.StatusCreated)

	fmt.Fprint(&r, "\n## Validaciones\n\n")
	registrar("Sin Idempotency-Key", operador, "", cuerpoVenta("4", "2026-10-10T10:00:00-03:00", 1190), http.StatusUnprocessableEntity)
	registrar("Total cero", operador, "k-v1", cuerpoVenta("4", "2026-10-10T10:00:00-03:00", 0), http.StatusUnprocessableEntity)
	registrar("Fecha futura", operador, "k-v2", cuerpoVenta("4", "2999-01-01T00:00:00Z", 1190), http.StatusUnprocessableEntity)
	registrar("ventaId que no es UUID", operador, "k-v3", `{"ventaId":"abc","fecha":"2026-10-10T10:00:00Z","total":1190}`, http.StatusUnprocessableEntity)

	fmt.Fprint(&r, "\n## IVA mensual antes de anular\n\n")
	anotarPeriodosVentas(t, &r, api, auditor)

	fmt.Fprint(&r, "\n## Anulación\n\n")
	rutaC := api + rutaVentas + "/6b1f0c1e-1a2b-4c3d-8e4f-000000000003"
	for _, paso := range []string{"Operador anula C", "Anular C otra vez"} {
		datos, _ := pedir(t, http.MethodPost, rutaC+"/anulacion", operador, `{"motivo":"Anulada en Registro de venta"}`,
			map[string]string{"X-Request-Id": "e2e-anular"}, http.StatusOK)
		var v ventaRespuesta
		if err := json.Unmarshal(datos, &v); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&r, "- %s → 200: %s %s.\n", paso, etiquetasVenta[v.VentaID], v.Estado)
	}
	datosC, _ := consultarCon(t, rutaC, auditor, http.StatusOK)
	var c ventaRespuesta
	if err := json.Unmarshal(datosC, &c); err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(&r, "- Auditor consulta C → 200: %s.\n", c.Estado)
	consultarCon(t, api+rutaVentas+"/6b1f0c1e-1a2b-4c3d-8e4f-0000000000ff", auditor, http.StatusNotFound)
	fmt.Fprintln(&r, "- Consultar una venta inexistente → 404.")
	pedir(t, http.MethodPost, rutaC+"/anulacion", auditor, `{"motivo":"Sin permiso"}`, nil, http.StatusForbidden)
	fmt.Fprintln(&r, "- Auditor intenta anular → 403.")
	pedir(t, http.MethodPost, api+rutaVentas+"/6b1f0c1e-1a2b-4c3d-8e4f-0000000000ff/anulacion", operador,
		`{"motivo":"No existe"}`, nil, http.StatusNotFound)
	fmt.Fprintln(&r, "- Anular una venta inexistente → 404.")

	fmt.Fprint(&r, "\n## IVA mensual después de anular\n\n")
	anotarPeriodosVentas(t, &r, api, auditor)

	fmt.Fprint(&r, "\n## Solicitudes simultáneas con la misma clave\n\n")
	var grupo sync.WaitGroup
	var mu sync.Mutex
	nuevas, repetidas := 0, 0
	for range 8 {
		grupo.Go(func() {
			_, h := pedir(t, http.MethodPost, api+rutaVentas, operador, cuerpoVenta("4", "2026-11-03T09:00:00-03:00", 5990),
				map[string]string{"Idempotency-Key": "k-d", "X-Request-Id": "e2e-simultanea"}, http.StatusCreated)
			mu.Lock()
			defer mu.Unlock()
			if h.Get("Idempotent-Replayed") == "true" {
				repetidas++
			} else {
				nuevas++
			}
		})
	}
	grupo.Wait()
	// Con solicitudes simultáneas el cliente puede abrir conexiones que no llega a usar. Se cierran
	// para que el servidor termine de inmediato al final de la prueba.
	clienteHTTP.CloseIdleConnections()
	fmt.Fprintf(&r, "- 8 solicitudes → %d nueva y %d repetidas.\n", nuevas, repetidas)
	anotarPeriodosVentas(t, &r, api, auditor)

	fmt.Fprint(&r, "\n## Auditoría en PostgreSQL\n\n")
	ctx := context.Background()
	conexion, err := pgx.Connect(ctx, baseDatos)
	if err != nil {
		t.Fatal(err)
	}
	defer conexion.Close(ctx)
	var ventasD int
	if err := conexion.QueryRow(ctx, `SELECT count(*) FROM ventas_iva WHERE venta_id = '6b1f0c1e-1a2b-4c3d-8e4f-000000000004'`).Scan(&ventasD); err != nil {
		t.Fatal(err)
	}
	fmt.Fprintf(&r, "- Filas guardadas para la venta D: %d.\n", ventasD)
	filas, err := conexion.Query(ctx, `SELECT accion, venta_id::text, usuario_id = $1, coalesce(request_id, '') FROM auditoria ORDER BY id`,
		"00000000-0000-4000-8000-000000000008")
	if err != nil {
		t.Fatal(err)
	}
	for filas.Next() {
		var accion, venta, requestID string
		var esOperador bool
		if err := filas.Scan(&accion, &venta, &esOperador, &requestID); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&r, "- %s de %s, por el operador: %t, request id %s.\n", accion, etiquetasVenta[venta], esOperador, requestID)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	if _, err := conexion.Exec(ctx, `UPDATE auditoria SET accion = 'borrado'`); err != nil && strings.Contains(err.Error(), "la auditoría no se modifica") {
		fmt.Fprintln(&r, "- Un UPDATE sobre auditoria es rechazado por la base.")
	} else {
		t.Fatalf("la auditoría aceptó un UPDATE: %v", err)
	}

	compararGolden(t, "testdata/ventas.golden.md", r.String())
}

func anotarPeriodosVentas(t *testing.T, r *strings.Builder, api, token string) {
	t.Helper()
	datos, _ := consultarCon(t, api+rutaIVA, token, http.StatusOK)
	var respuesta struct {
		Periodos []struct {
			Periodo                        string
			Neto, IVA, Total, IVAAcumulado int64
		}
	}
	if err := json.Unmarshal(datos, &respuesta); err != nil {
		t.Fatal(err)
	}
	for _, p := range respuesta.Periodos {
		fmt.Fprintf(r, "- %s: neto %d, IVA %d, total %d, acumulado %d.\n", p.Periodo, p.Neto, p.IVA, p.Total, p.IVAAcumulado)
	}
}

func compararGolden(t *testing.T, archivo, obtenido string) {
	t.Helper()
	if *actualizarGolden {
		if err := os.WriteFile(archivo, []byte(obtenido), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	esperado, err := os.ReadFile(archivo)
	if err != nil {
		t.Fatalf("%v (genera el golden con -actualizar y revísalo)", err)
	}
	if obtenido != string(esperado) {
		t.Fatalf("el reporte difiere de %s\n%s", archivo, obtenido)
	}
}
