//go:build e2e

package e2e

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"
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

func arrancarAPI(t *testing.T, zona, entorno, baseDatos string) string {
	t.Helper()
	return arrancar(t, "BINARIO_IVA_E2E", []string{
		"API_PORT=0", "API_ENV=" + entorno, "TZ=" + zona, "DATABASE_URL=" + baseDatos,
	})
}

func consultar(t *testing.T, url string, codigo int) ([]byte, http.Header) {
	t.Helper()
	respuesta, err := clienteHTTP.Get(url)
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
	cuerpo, cabeceras := consultar(t, url, codigo)
	if !strings.HasPrefix(cabeceras.Get("Content-Type"), "application/problem+json") {
		t.Fatalf("respuesta de error fuera del contrato: %s", cabeceras.Get("Content-Type"))
	}
	var datos struct{ Status int }
	if err := json.Unmarshal(cuerpo, &datos); err != nil || datos.Status != codigo || !strings.Contains(string(cuerpo), detalle) {
		t.Fatalf("problema inesperado: %s", cuerpo)
	}
}
