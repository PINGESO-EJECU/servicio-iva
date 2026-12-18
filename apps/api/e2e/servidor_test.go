//go:build e2e

package e2e

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"servicio-iva/internal/auth"
)

var clienteHTTP = &http.Client{Timeout: 8 * time.Second}

func variable(t *testing.T, nombre string) string {
	t.Helper()
	valor := os.Getenv(nombre)
	if valor == "" {
		t.Fatalf("falta %s, ejecuta pnpm test:e2e:api", nombre)
	}
	return valor
}

func arrancar(t *testing.T, nombreBinario string, entorno []string, argumentos ...string) string {
	t.Helper()
	proceso := exec.Command(variable(t, nombreBinario), argumentos...)
	proceso.Env = append(os.Environ(), entorno...)
	proceso.Stderr = os.Stderr
	salida, err := proceso.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := proceso.Start(); err != nil {
		t.Fatal(err)
	}

	puerto := make(chan int, 1)
	terminado := make(chan error, 1)
	go func() {
		lectura := bufio.NewScanner(salida)
		for lectura.Scan() {
			var evento struct{ Puerto int }
			if json.Unmarshal(lectura.Bytes(), &evento) == nil && evento.Puerto > 0 {
				select {
				case puerto <- evento.Puerto:
				default:
				}
			}
		}
		terminado <- proceso.Wait()
		close(terminado)
	}()

	t.Cleanup(func() {
		_ = proceso.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-terminado:
			if err != nil {
				t.Errorf("cierre del servidor: %v", err)
			}
		case <-time.After(7 * time.Second):
			_ = proceso.Process.Kill()
			<-terminado
			t.Error("el servidor no cerró a tiempo para guardar cobertura")
		}
	})

	select {
	case seleccionado := <-puerto:
		return fmt.Sprintf("http://127.0.0.1:%d", seleccionado)
	case err := <-terminado:
		t.Fatalf("el servidor terminó antes de abrir un puerto: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("el servidor no anunció su puerto")
	}
	return ""
}

func arrancarAPI(t *testing.T, zona, entorno, baseDatos, jwksURL string, extra ...string) string {
	t.Helper()
	return arrancar(t, "BINARIO_IVA_E2E", append([]string{
		"API_PORT=0", "API_ENV=" + entorno, "TZ=" + zona, "DATABASE_URL=" + baseDatos,
		"AUTH_JWKS_URL=" + jwksURL, "AUTH_ISSUER=" + auth.EmisorIdentidad, "AUTH_AUDIENCE=iva",
	}, extra...))
}

// identidad publica un JWKS de prueba, como lo haría Identidad (Grupo 6).
type identidad struct {
	emisor *auth.EmisorPrueba
	URL    string
}

func prepararIdentidad(t *testing.T) identidad {
	t.Helper()
	emisor, err := auth.NuevoEmisorPrueba("llave-e2e")
	if err != nil {
		t.Fatal(err)
	}
	servidor := httptest.NewServer(emisor.JWKS())
	t.Cleanup(servidor.Close)
	return identidad{emisor: emisor, URL: servidor.URL + "/.well-known/jwks.json"}
}

// token firma una sesión con los permisos que la matriz da al rol.
func (i identidad) token(rol string) string {
	return i.emisor.TokenDeRol(rol, "00000000-0000-4000-8000-0000000000"+fmt.Sprintf("%02d", len(rol)), "registro-ventas", "iva")
}

// prepararBase deja la base vacía y aplica las migraciones Up de db/migrations, igual que Goose.
func prepararBase(t *testing.T, url string) {
	t.Helper()
	ctx := context.Background()
	conexion, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conexion.Close(ctx)
	if _, err := conexion.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	archivos, err := filepath.Glob("../db/migrations/*.sql")
	if err != nil || len(archivos) == 0 {
		t.Fatalf("no se encontraron migraciones: %v", err)
	}
	sort.Strings(archivos)
	for _, archivo := range archivos {
		contenido, err := os.ReadFile(archivo)
		if err != nil {
			t.Fatal(err)
		}
		subir, _, _ := strings.Cut(string(contenido), "-- +goose Down")
		subir = strings.NewReplacer("-- +goose Up", "", "-- +goose StatementBegin", "", "-- +goose StatementEnd", "").Replace(subir)
		if _, err := conexion.Exec(ctx, subir); err != nil {
			t.Fatalf("migración %s: %v", archivo, err)
		}
	}
}

// sembrarPeriodos registra una venta por mes para los escenarios de filtros y exportación.
func sembrarPeriodos(t *testing.T, api string, ident identidad) {
	t.Helper()
	for n, venta := range []struct{ fecha, total string }{
		{"2026-09-15T12:00:00-03:00", "10000000"},
		{"2026-10-15T12:00:00-03:00", "12500000"},
		{"2026-11-15T12:00:00-03:00", "8750000"},
	} {
		cuerpo := fmt.Sprintf(`{"ventaId":"00000000-0000-4000-9000-00000000000%d","fecha":"%s","total":%s}`, n+1, venta.fecha, venta.total)
		pedir(t, http.MethodPost, api+"/api/ventas-iva", ident.token("operador"), cuerpo,
			map[string]string{"Idempotency-Key": fmt.Sprintf("semilla-%d", n)}, http.StatusCreated)
	}
}

// pedir hace una petición con sesión (cookie) opcional y comprueba el código.
func pedir(t *testing.T, metodo, url, token, cuerpo string, cabeceras map[string]string, codigo int) ([]byte, http.Header) {
	t.Helper()
	var lector io.Reader
	if cuerpo != "" {
		lector = strings.NewReader(cuerpo)
	}
	solicitud, err := http.NewRequest(metodo, url, lector)
	if err != nil {
		t.Fatal(err)
	}
	if cuerpo != "" {
		solicitud.Header.Set("Content-Type", "application/json")
	}
	for nombre, valor := range cabeceras {
		solicitud.Header.Set(nombre, valor)
	}
	if token != "" {
		solicitud.AddCookie(&http.Cookie{Name: "sesion", Value: token})
	}
	return leerRespuesta(t, solicitud, codigo)
}

func consultar(t *testing.T, url string, codigo int) ([]byte, http.Header) {
	t.Helper()
	return pedir(t, http.MethodGet, url, "", "", nil, codigo)
}

func consultarCon(t *testing.T, url, token string, codigo int) ([]byte, http.Header) {
	t.Helper()
	return pedir(t, http.MethodGet, url, token, "", nil, codigo)
}

func leerRespuesta(t *testing.T, solicitud *http.Request, codigo int) ([]byte, http.Header) {
	t.Helper()
	url := solicitud.URL.String()
	respuesta, err := clienteHTTP.Do(solicitud)
	if err != nil {
		t.Fatal(err)
	}
	defer respuesta.Body.Close()
	cuerpo, err := io.ReadAll(respuesta.Body)
	if err != nil {
		t.Fatal(err)
	}
	if respuesta.StatusCode != codigo {
		detalle := string(cuerpo)
		if !utf8.Valid(cuerpo) {
			detalle = fmt.Sprintf("respuesta binaria de %d bytes", len(cuerpo))
		}
		t.Fatalf("%s devolvió %d, se esperaba %d: %s", url, respuesta.StatusCode, codigo, detalle)
	}
	return cuerpo, respuesta.Header
}

func problema(t *testing.T, url string, codigo int, detalle string) {
	t.Helper()
	problemaCon(t, url, "", codigo, detalle)
}

func problemaCon(t *testing.T, url, token string, codigo int, detalle string) {
	t.Helper()
	cuerpo, cabeceras := consultarCon(t, url, token, codigo)
	comprobarProblema(t, cuerpo, cabeceras, codigo, detalle)
}

func comprobarProblema(t *testing.T, cuerpo []byte, cabeceras http.Header, codigo int, detalle string) {
	t.Helper()
	if !strings.HasPrefix(cabeceras.Get("Content-Type"), "application/problem+json") {
		t.Fatalf("respuesta de error fuera del contrato: %s", cabeceras.Get("Content-Type"))
	}
	var datos struct{ Status int }
	if err := json.Unmarshal(cuerpo, &datos); err != nil || datos.Status != codigo || !strings.Contains(string(cuerpo), detalle) {
		t.Fatalf("problema inesperado: %s", cuerpo)
	}
}
