package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func prepararVerificador(t *testing.T, audiencia string) (*EmisorPrueba, *Verificador, *atomic.Int32) {
	t.Helper()
	emisor, err := NuevoEmisorPrueba("llave-1")
	if err != nil {
		t.Fatal(err)
	}
	lecturas := &atomic.Int32{}
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lecturas.Add(1)
		emisor.JWKS().ServeHTTP(w, r)
	}))
	t.Cleanup(servidor.Close)
	return emisor, NuevoVerificador(servidor.URL, EmisorIdentidad, audiencia), lecturas
}

func TestVerificarTokenValido(t *testing.T) {
	emisor, v, lecturas := prepararVerificador(t, "iva")
	token := emisor.TokenDeRol("auditor", "7b0e7c1e-0000-4000-8000-000000000001", "registro-ventas", "iva")
	for range 3 {
		sesion, err := v.Verificar(context.Background(), token)
		if err != nil {
			t.Fatal(err)
		}
		if sesion.UsuarioID == "" || sesion.Rol != "auditor" || !sesion.Tiene(PermisoExportar) || sesion.Tiene(PermisoOperar) {
			t.Fatalf("sesión inesperada: %+v", sesion)
		}
	}
	if lecturas.Load() != 1 {
		t.Fatalf("el JWKS debe leerse una vez y quedar en memoria, se leyó %d veces", lecturas.Load())
	}
}

func TestVerificarRechazos(t *testing.T) {
	emisor, v, _ := prepararVerificador(t, "iva")
	otro, err := NuevoEmisorPrueba("llave-1")
	if err != nil {
		t.Fatal(err)
	}
	valido := emisor.TokenDeRol("operador", "usuario-1", "iva")
	partes := strings.Split(valido, ".")
	casos := map[string]string{
		"vacío":           "",
		"sin firma":       partes[0] + "." + partes[1],
		"firma de otro":   otro.TokenDeRol("operador", "usuario-1", "iva"),
		"carga alterada":  partes[0] + "." + strings.Split(emisor.TokenDeRol("administrador", "usuario-1", "iva"), ".")[1] + "." + partes[2],
		"vencido":         emisor.Firmar(Reclamos{Emisor: EmisorIdentidad, Usuario: "u", Audiencia: []string{"iva"}, Expira: time.Now().Add(-time.Minute)}),
		"otro emisor":     emisor.Firmar(Reclamos{Emisor: "falso", Usuario: "u", Audiencia: []string{"iva"}, Expira: time.Now().Add(time.Hour)}),
		"otra audiencia":  emisor.TokenDeRol("operador", "usuario-1", "stock"),
		"sin usuario":     emisor.Firmar(Reclamos{Emisor: EmisorIdentidad, Audiencia: []string{"iva"}, Expira: time.Now().Add(time.Hour)}),
		"algoritmo none":  "eyJhbGciOiJub25lIiwia2lkIjoibGxhdmUtMSJ9." + partes[1] + ".",
		"llave inventada": strings.Replace(valido, partes[0], "eyJhbGciOiJFZERTQSIsImtpZCI6Im5vLWV4aXN0ZSJ9", 1),
	}
	for nombre, token := range casos {
		if _, err := v.Verificar(context.Background(), token); !errors.Is(err, ErrTokenInvalido) {
			t.Errorf("%s: se esperaba ErrTokenInvalido, llegó %v", nombre, err)
		}
	}
}

func TestIdentidadCaida(t *testing.T) {
	emisor, err := NuevoEmisorPrueba("llave-1")
	if err != nil {
		t.Fatal(err)
	}
	v := NuevoVerificador("http://127.0.0.1:1/.well-known/jwks.json", EmisorIdentidad, "")
	token := emisor.TokenDeRol("operador", "usuario-1")
	if _, err := v.Verificar(context.Background(), token); !errors.Is(err, ErrIdentidadNoDisponible) {
		t.Fatalf("se esperaba ErrIdentidadNoDisponible, llegó %v", err)
	}
	// El segundo intento dentro de la espera no vuelve a llamar a Identidad.
	if _, err := v.Verificar(context.Background(), token); !errors.Is(err, ErrIdentidadNoDisponible) {
		t.Fatalf("se esperaba ErrIdentidadNoDisponible, llegó %v", err)
	}
}
