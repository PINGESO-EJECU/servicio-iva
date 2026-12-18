package ventas

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"servicio-iva/internal/clientes/ventas/simulador"
	"servicio-iva/internal/registro"
	"servicio-iva/internal/service"
)

func TestListarVentasContraElSimulador(t *testing.T) {
	var autorizacion, requestID string
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		autorizacion, requestID = r.Header.Get("Authorization"), r.Header.Get(registro.Cabecera)
		simulador.Handler().ServeHTTP(w, r)
	}))
	defer servidor.Close()
	cliente, err := Nuevo(servidor.URL)
	if err != nil {
		t.Fatal(err)
	}
	ctx := registro.ConRequestID(context.Background(), "req-1")
	ventas, err := cliente.ListarVentas(ctx, "token-usuario", 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(ventas) != len(simulador.Ventas()) || ventas[0].Estado != service.EstadoConfirmada || ventas[0].Total != 11990 {
		t.Fatalf("ventas inesperadas: %+v", ventas)
	}
	if autorizacion != "Bearer token-usuario" || requestID != "req-1" {
		t.Fatalf("no se reenviaron el token o el request id: %q %q", autorizacion, requestID)
	}
}

func TestListarVentasErrores(t *testing.T) {
	for _, caso := range []struct {
		nombre    string
		responder http.HandlerFunc
		esperado  error
	}{
		{"sesión rechazada", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) }, service.ErrVentasSesionRechazada},
		{"caída", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }, service.ErrVentasNoDisponible},
		{"no es JSON", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) }, service.ErrVentasRespuestaInvalida},
		{"sin id", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`[{"id":"x","fecha":"2026-11-01T00:00:00Z","estado":"confirmada","total":1}]`))
		}, service.ErrVentasRespuestaInvalida},
		{"código inesperado", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }, service.ErrVentasRespuestaInvalida},
	} {
		servidor := httptest.NewServer(caso.responder)
		cliente, _ := Nuevo(servidor.URL)
		if _, err := cliente.ListarVentas(context.Background(), "t", 10, 0); !errors.Is(err, caso.esperado) {
			t.Errorf("%s: se esperaba %v, llegó %v", caso.nombre, caso.esperado, err)
		}
		servidor.Close()
	}
	cliente, _ := Nuevo("http://127.0.0.1:1")
	if _, err := cliente.ListarVentas(context.Background(), "t", 10, 0); !errors.Is(err, service.ErrVentasNoDisponible) {
		t.Fatalf("sin conexión se esperaba ErrVentasNoDisponible, llegó %v", err)
	}
	if _, err := Nuevo("replace-with-registro-de-venta-url"); err == nil {
		t.Fatal("una VENTAS_URL inválida debe rechazarse")
	}
}
