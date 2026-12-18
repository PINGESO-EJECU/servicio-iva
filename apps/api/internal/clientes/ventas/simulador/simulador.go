// Package simulador imita Registro de venta (Grupo 9) para desarrollo y pruebas: responde
// GET /api/ventas y GET /api/ventas/{id} con los campos de contracts/externos/registro-ventas.yaml.
package simulador

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

//go:embed ventas.json
var ventasJSON []byte

// Ventas devuelve las ventas simuladas, tal como las enviaría el Grupo 9.
func Ventas() []json.RawMessage {
	var ventas []json.RawMessage
	if err := json.Unmarshal(ventasJSON, &ventas); err != nil {
		panic("ventas simuladas inválidas: " + err.Error())
	}
	return ventas
}

// Handler responde como Registro de venta. Exige un Bearer (no valida la firma: eso lo hace el
// Grupo 9) y pagina con limite y desplazamiento, con los mismos límites del contrato.
func Handler() http.Handler {
	ventas := Ventas()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ventas", func(w http.ResponseWriter, r *http.Request) {
		if !conSesion(w, r) {
			return
		}
		limite, err1 := entero(r, "limite", 50)
		desplazamiento, err2 := entero(r, "desplazamiento", 0)
		if err1 != nil || err2 != nil || limite < 1 || limite > 100 || desplazamiento < 0 {
			problema(w, http.StatusUnprocessableEntity, "limite debe estar entre 1 y 100 y desplazamiento ser mayor o igual a 0")
			return
		}
		inicio := min(desplazamiento, len(ventas))
		fin := min(inicio+limite, len(ventas))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ventas[inicio:fin])
	})
	mux.HandleFunc("GET /api/ventas/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !conSesion(w, r) {
			return
		}
		for _, venta := range ventas {
			var campos struct {
				ID string `json:"id"`
			}
			if json.Unmarshal(venta, &campos) == nil && strings.EqualFold(campos.ID, r.PathValue("id")) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write(venta)
				return
			}
		}
		problema(w, http.StatusNotFound, "venta no encontrada")
	})
	return mux
}

func conSesion(w http.ResponseWriter, r *http.Request) bool {
	if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
		if cookie, err := r.Cookie("sesion"); err != nil || cookie.Value == "" {
			problema(w, http.StatusUnauthorized, "falta la sesión")
			return false
		}
	}
	return true
}

func entero(r *http.Request, nombre string, porDefecto int) (int, error) {
	valor := r.URL.Query().Get(nombre)
	if valor == "" {
		return porDefecto, nil
	}
	return strconv.Atoi(valor)
}

func problema(w http.ResponseWriter, estado int, detalle string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(estado)
	_ = json.NewEncoder(w).Encode(map[string]any{"title": http.StatusText(estado), "status": estado, "detail": detalle})
}
