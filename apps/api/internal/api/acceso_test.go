package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"servicio-iva/internal/auth"
	"servicio-iva/internal/service"
)

const ventaPrueba = "0f8fad5b-d9cb-469f-a165-70867728950e"

// repoMemoria responde siempre bien: estas pruebas solo miran quién puede entrar.
type repoMemoria struct{}

func (repoMemoria) ResumirPeriodos(context.Context, string, string) ([]service.PeriodoIVA, error) {
	return []service.PeriodoIVA{{Periodo: "2026-11", Neto: 10076, IVA: 1914, Total: 11990, IVAAcumulado: 1914}}, nil
}
func (repoMemoria) RegistrarVenta(_ context.Context, _ service.Actor, _, _ string, v service.Venta) (service.Venta, bool, error) {
	return v, false, nil
}
func (repoMemoria) ObtenerVenta(context.Context, string) (service.Venta, error) {
	return service.Venta{VentaID: ventaPrueba, Estado: service.EstadoVigente}, nil
}
func (repoMemoria) AnularVenta(context.Context, service.Actor, string, string) (service.Venta, error) {
	return service.Venta{VentaID: ventaPrueba, Estado: service.EstadoAnulada}, nil
}
func (repoMemoria) GuardarSincronizadas(_ context.Context, _ service.Actor, ventas []service.Venta) (int, error) {
	return len(ventas), nil
}

type fuenteMemoria struct{}

func (fuenteMemoria) ListarVentas(context.Context, string, int, int) ([]service.VentaOrigen, error) {
	return []service.VentaOrigen{}, nil
}

type endpoint struct {
	nombre, metodo, ruta, cuerpo, permiso string
}

var endpoints = []endpoint{
	{"listar períodos", http.MethodGet, "/api/periodos-iva", "", auth.PermisoConsultar},
	{"exportar Excel", http.MethodGet, "/api/periodos-iva/exportaciones", "", auth.PermisoExportar},
	{"registrar venta", http.MethodPost, "/api/ventas-iva",
		`{"ventaId":"` + ventaPrueba + `","fecha":"2026-11-10T15:00:00-03:00","total":11990}`, auth.PermisoOperar},
	{"consultar venta", http.MethodGet, "/api/ventas-iva/" + ventaPrueba, "", auth.PermisoConsultar},
	{"anular venta", http.MethodPost, "/api/ventas-iva/" + ventaPrueba + "/anulacion", `{"motivo":"Anulada en caja"}`, auth.PermisoOperar},
	{"sincronizar ventas", http.MethodPost, "/api/ventas-iva/sincronizacion", "", auth.PermisoOperar},
}

func prepararAPI(t *testing.T, jwksURL string) http.Handler {
	t.Helper()
	mux, _ := Nueva(Dependencias{
		Entorno:     "test",
		Servicio:    service.Nuevo(repoMemoria{}, fuenteMemoria{}),
		Verificador: auth.NuevoVerificador(jwksURL, auth.EmisorIdentidad, "iva"),
	})
	return mux
}

func pedir(t *testing.T, h http.Handler, e endpoint, token string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(e.metodo, e.ruta, strings.NewReader(e.cuerpo))
	if e.cuerpo != "" {
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Idempotency-Key", "prueba-"+e.nombre)
	}
	if token != "" {
		r.AddCookie(&http.Cookie{Name: "sesion", Value: token})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// TestMatrizDeAcceso recorre cada endpoint con cada rol. Si alguien quita la protección de un
// endpoint o cambia un permiso, esta prueba falla.
func TestMatrizDeAcceso(t *testing.T) {
	emisor, err := auth.NuevoEmisorPrueba("llave-acceso")
	if err != nil {
		t.Fatal(err)
	}
	jwks := httptest.NewServer(emisor.JWKS())
	defer jwks.Close()
	h := prepararAPI(t, jwks.URL)

	for _, e := range endpoints {
		for rol, permisos := range auth.PermisosPorRol {
			permitido := false
			for _, p := range permisos {
				permitido = permitido || p == e.permiso
			}
			w := pedir(t, h, e, emisor.TokenDeRol(rol, "usuario-"+rol, "iva"))
			if permitido && (w.Code < 200 || w.Code > 299) {
				t.Errorf("%s como %s: se esperaba 2xx, llegó %d %s", e.nombre, rol, w.Code, w.Body)
			}
			if !permitido && w.Code != http.StatusForbidden {
				t.Errorf("%s como %s: se esperaba 403, llegó %d", e.nombre, rol, w.Code)
			}
		}

		rechazos := map[string]string{
			"sin sesión":     "",
			"token alterado": emisor.TokenDeRol("administrador", "u", "iva") + "x",
			"otra audiencia": emisor.TokenDeRol("administrador", "u", "stock"),
			"vencido": emisor.Firmar(auth.Reclamos{Emisor: auth.EmisorIdentidad, Usuario: "u", Rol: "administrador",
				Permisos: auth.PermisosPorRol["administrador"], Audiencia: []string{"iva"}, Expira: time.Now().Add(-time.Second)}),
		}
		for caso, token := range rechazos {
			w := pedir(t, h, e, token)
			if w.Code != http.StatusUnauthorized || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/problem+json") ||
				w.Header().Get("WWW-Authenticate") == "" {
				t.Errorf("%s %s: se esperaba 401 problem+json con WWW-Authenticate, llegó %d %v", e.nombre, caso, w.Code, w.Header())
			}
		}
	}
}

func TestIdentidadCaidaDevuelve503(t *testing.T) {
	emisor, err := auth.NuevoEmisorPrueba("llave-acceso")
	if err != nil {
		t.Fatal(err)
	}
	h := prepararAPI(t, "http://127.0.0.1:1/.well-known/jwks.json")
	w := pedir(t, h, endpoints[0], emisor.TokenDeRol("administrador", "u", "iva"))
	var problema struct {
		Status int    `json:"status"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &problema); err != nil || w.Code != http.StatusServiceUnavailable ||
		problema.Status != http.StatusServiceUnavailable || !strings.Contains(problema.Detail, "Identidad") {
		t.Fatalf("se esperaba 503 por Identidad caída, llegó %d %s", w.Code, w.Body)
	}
}

func TestIdempotencyKeyObligatoria(t *testing.T) {
	emisor, err := auth.NuevoEmisorPrueba("llave-acceso")
	if err != nil {
		t.Fatal(err)
	}
	jwks := httptest.NewServer(emisor.JWKS())
	defer jwks.Close()
	h := prepararAPI(t, jwks.URL)
	r := httptest.NewRequest(http.MethodPost, "/api/ventas-iva", strings.NewReader(endpoints[2].cuerpo))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+emisor.TokenDeRol("operador", "u", "iva"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "Idempotency-Key") {
		t.Fatalf("sin Idempotency-Key se esperaba 422, llegó %d %s", w.Code, w.Body)
	}
}

// TestTodoEndpointDeclaraSeguridad evita que un endpoint nuevo de /api quede abierto por olvido.
func TestTodoEndpointDeclaraSeguridad(t *testing.T) {
	_, contrato := Nueva(Dependencias{Entorno: "test"})
	revisadas := 0
	for ruta, item := range contrato.OpenAPI().Paths {
		if !strings.HasPrefix(ruta, "/api/") {
			continue
		}
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Put, item.Patch, item.Delete} {
			if op == nil {
				continue
			}
			revisadas++
			if len(op.Security) == 0 || len(op.Middlewares) == 0 {
				t.Errorf("%s %s no exige sesión", op.Method, ruta)
			}
		}
	}
	if revisadas != len(endpoints) {
		t.Errorf("hay %d operaciones en /api y la matriz prueba %d: agrega las nuevas a endpoints", revisadas, len(endpoints))
	}
}
