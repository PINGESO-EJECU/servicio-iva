//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"

	"servicio-iva/internal/clientes/ventas/simulador"
)

const rutaSincronizacion = "/api/ventas-iva/sincronizacion"

// TestSincronizacionConRegistroDeVenta consume Registro de venta (Grupo 9) a través de su
// simulador, que cumple contracts/externos/registro-ventas.yaml, y también lo prueba caído y
// rechazando la sesión.
func TestSincronizacionConRegistroDeVenta(t *testing.T) {
	baseDatos := variable(t, "TEST_DATABASE_URL")
	prepararBase(t, baseDatos)
	ident := prepararIdentidad(t)
	operador, auditor := ident.token("operador"), ident.token("auditor")

	var llamadas atomic.Int32
	var autorizacion, requestID atomic.Value
	ventas := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		llamadas.Add(1)
		autorizacion.Store(r.Header.Get("Authorization"))
		requestID.Store(r.Header.Get("X-Request-Id"))
		simulador.Handler().ServeHTTP(w, r)
	}))
	defer ventas.Close()
	api := arrancarAPI(t, "UTC", "test", baseDatos, ident.URL, "VENTAS_URL="+ventas.URL)

	var r strings.Builder
	fmt.Fprintln(&r, "# Sincronización con Registro de venta")
	sincronizar := func(paso, url, token string, codigo int) {
		t.Helper()
		datos, cabeceras := pedir(t, http.MethodPost, url+rutaSincronizacion, token, "",
			map[string]string{"X-Request-Id": "e2e-sincronizacion"}, codigo)
		if codigo != http.StatusOK {
			comprobarProblema(t, datos, cabeceras, codigo, "")
			var p struct{ Detail string }
			_ = json.Unmarshal(datos, &p)
			fmt.Fprintf(&r, "- %s → %d: %s\n", paso, codigo, p.Detail)
			return
		}
		var res struct{ Leidas, Nuevas, YaRegistradas, Omitidas int }
		if err := json.Unmarshal(datos, &res); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&r, "- %s → 200: leídas %d, nuevas %d, ya registradas %d, omitidas %d.\n",
			paso, res.Leidas, res.Nuevas, res.YaRegistradas, res.Omitidas)
	}

	fmt.Fprint(&r, "\n## Con el simulador del Grupo 9\n\n")
	sincronizar("Auditor sin iva:operar", api, auditor, http.StatusForbidden)
	sincronizar("Operador sincroniza", api, operador, http.StatusOK)
	if autorizacion.Load() != "Bearer "+operador || requestID.Load() != "e2e-sincronizacion" {
		t.Fatal("la llamada a Registro de venta no reenvió el token o el X-Request-Id")
	}
	fmt.Fprintln(&r, "- Registro de venta recibió el token del operador y el mismo X-Request-Id.")
	sincronizar("Repetir la sincronización", api, operador, http.StatusOK)
	anotarPeriodosVentas(t, &r, api, auditor)

	fmt.Fprint(&r, "\n## Fallas del proveedor\n\n")
	caido := httptest.NewServer(http.NotFoundHandler())
	caido.Close()
	sinProveedor := arrancarAPI(t, "UTC", "test", baseDatos, ident.URL, "VENTAS_URL="+caido.URL)
	sincronizar("Registro de venta caído", sinProveedor, operador, http.StatusServiceUnavailable)
	rechaza := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer rechaza.Close()
	conRechazo := arrancarAPI(t, "UTC", "test", baseDatos, ident.URL, "VENTAS_URL="+rechaza.URL)
	sincronizar("Registro de venta rechaza la sesión", conRechazo, operador, http.StatusBadGateway)
	sinConfigurar := arrancarAPI(t, "UTC", "test", baseDatos, ident.URL)
	sincronizar("Sin VENTAS_URL", sinConfigurar, operador, http.StatusServiceUnavailable)

	fmt.Fprint(&r, "\n## Auditoría\n\n")
	ctx := context.Background()
	conexion, err := pgx.Connect(ctx, baseDatos)
	if err != nil {
		t.Fatal(err)
	}
	defer conexion.Close(ctx)
	filas, err := conexion.Query(ctx, `SELECT accion, count(*) FROM auditoria GROUP BY accion ORDER BY accion`)
	if err != nil {
		t.Fatal(err)
	}
	for filas.Next() {
		var accion string
		var cantidad int
		if err := filas.Scan(&accion, &cantidad); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&r, "- %s: %d.\n", accion, cantidad)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	if llamadas.Load() != 2 {
		t.Fatalf("se esperaban 2 llamadas al simulador (una página por sincronización), hubo %d", llamadas.Load())
	}
	compararGolden(t, "testdata/sincronizacion.golden.md", r.String())
}
