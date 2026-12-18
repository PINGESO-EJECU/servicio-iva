//go:build e2e

package e2e

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaludYWeb(t *testing.T) {
	baseDatos := variable(t, "TEST_DATABASE_URL")
	prepararBase(t, baseDatos)
	ident := prepararIdentidad(t)
	api := arrancarAPI(t, "UTC", "test", baseDatos, ident.URL)
	sembrarPeriodos(t, api, ident)
	consultar(t, api+"/healthz", http.StatusOK)
	consultar(t, api+"/readyz", http.StatusOK)
	consultar(t, api+"/api/openapi.yaml", http.StatusOK)

	archivos := t.TempDir()
	if err := os.Mkdir(filepath.Join(archivos, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	for ruta, contenido := range map[string]string{
		"index.html":           "<!doctype html><title>Resumen de IVA</title>",
		"assets/indice.js":     "export {}\n",
		"mockServiceWorker.js": "// trabajador de prueba\n",
	} {
		if err := os.WriteFile(filepath.Join(archivos, ruta), []byte(contenido), 0644); err != nil {
			t.Fatal(err)
		}
	}
	web := arrancar(t, "BINARIO_WEB_E2E", []string{"BACKEND_URL=" + api},
		"-puerto", "0", "-directorio", archivos)
	consultar(t, web+"/healthz", http.StatusOK)
	for _, ruta := range []string{"/", "/consulta/iva"} {
		cuerpo, cabeceras := consultar(t, web+ruta, http.StatusOK)
		if !strings.Contains(string(cuerpo), "Resumen de IVA") || cabeceras.Get("X-Content-Type-Options") != "nosniff" ||
			cabeceras.Get("Referrer-Policy") != "strict-origin-when-cross-origin" || cabeceras.Get("Cache-Control") != "no-cache" {
			t.Fatalf("respuesta SPA inesperada: %v, %s", cabeceras, cuerpo)
		}
	}
	_, cabeceras := consultar(t, web+"/assets/indice.js", http.StatusOK)
	if !strings.Contains(cabeceras.Get("Cache-Control"), "immutable") {
		t.Fatal("falta caché inmutable para los recursos de Vite")
	}
	consultar(t, web+"/mockServiceWorker.js", http.StatusOK)
	consultar(t, web+"/assets/no-existe.js", http.StatusNotFound)
	consultar(t, web+"/no-existe.js", http.StatusNotFound)
	problema(t, web+rutaIVA, http.StatusUnauthorized, "Falta la sesión")
	cuerpo, cabecerasAPI := consultarCon(t, web+rutaIVA+"?desde=2026-11", ident.token("auditor"), http.StatusOK)
	if cabecerasAPI.Get("X-Request-Id") == "" {
		t.Fatal("la respuesta a través del proxy perdió X-Request-Id")
	}
	if !strings.Contains(string(cuerpo), "2026-11") || strings.Contains(string(cuerpo), "2026-10") {
		t.Fatalf("el proxy perdió el filtro: %s", cuerpo)
	}
	filas := descargarPlanilla(t, web+rutaExcel+"?desde=2026-11", ident.token("auditor"))
	if len(filas) != 2 || filas[1][0] != "2026-11" || filas[1][3] != "8750000" {
		t.Fatalf("planilla inesperada a través del proxy: %v", filas)
	}
}

func TestServicioSinBaseDisponible(t *testing.T) {
	api := arrancarAPI(t, "UTC", "prod", "postgres://iva@127.0.0.1:1/iva?sslmode=disable", "http://127.0.0.1:1/.well-known/jwks.json")
	consultar(t, api+"/healthz", http.StatusOK)
	problema(t, api+"/readyz", http.StatusServiceUnavailable, "PostgreSQL no está disponible")
	consultar(t, api+"/api/docs", http.StatusNotFound)
	consultar(t, api+"/api/openapi.yaml", http.StatusNotFound)
}
