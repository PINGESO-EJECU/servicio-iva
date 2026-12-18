package registro

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMiddlewareRequestID(t *testing.T) {
	var salida bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&salida, nil))
	var visto string
	h := Middleware(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visto = RequestID(r.Context())
		w.WriteHeader(http.StatusTeapot)
	}))

	for _, caso := range []struct{ recibido, esperado string }{
		{"abc-123", "abc-123"},
		{"", ""},
		{"inyección\n", ""},
	} {
		salida.Reset()
		r := httptest.NewRequest(http.MethodGet, "/api/periodos-iva?desde=2026-01", nil)
		if caso.recibido != "" {
			r.Header.Set(Cabecera, caso.recibido)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		id := w.Header().Get(Cabecera)
		if id == "" || id != visto || (caso.esperado != "" && id != caso.esperado) || !idValido.MatchString(id) {
			t.Fatalf("request id %q (visto %q) para %q", id, visto, caso.recibido)
		}
		var evento map[string]any
		if err := json.Unmarshal(salida.Bytes(), &evento); err != nil {
			t.Fatal(err)
		}
		if evento["request_id"] != id || evento["estado"] != float64(http.StatusTeapot) ||
			evento["ruta"] != "/api/periodos-iva" || evento["level"] != "WARN" {
			t.Fatalf("log inesperado: %s", salida.String())
		}
	}
}
