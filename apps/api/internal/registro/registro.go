// Package registro agrega X-Request-Id y un log JSON por cada petición HTTP.
package registro

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"regexp"
	"time"
)

// Cabecera con la que se correlacionan los logs entre microservicios.
const Cabecera = "X-Request-Id"

type claveContexto struct{}

var idValido = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

// RequestID devuelve el identificador de la petición en curso.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(claveContexto{}).(string)
	return id
}

// ConRequestID guarda un identificador en el contexto (útil en pruebas).
func ConRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, claveContexto{}, id)
}

// Middleware reutiliza el X-Request-Id recibido si es seguro, o crea uno, lo devuelve en la
// respuesta, lo deja en la petición (para reenviarlo a otros servicios) y registra un log.
// El log no incluye la query, cookies ni cabeceras: así no se filtra la sesión.
func Middleware(logger *slog.Logger, siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		id := r.Header.Get(Cabecera)
		if !idValido.MatchString(id) {
			id = nuevoID()
		}
		r.Header.Set(Cabecera, id)
		w.Header().Set(Cabecera, id)
		respuesta := &escritor{ResponseWriter: w, estado: http.StatusOK}
		siguiente.ServeHTTP(respuesta, r.WithContext(ConRequestID(r.Context(), id)))

		nivel := slog.LevelInfo
		if respuesta.estado >= 500 {
			nivel = slog.LevelError
		} else if respuesta.estado >= 400 {
			nivel = slog.LevelWarn
		}
		logger.LogAttrs(r.Context(), nivel, "petición atendida",
			slog.String("request_id", id),
			slog.String("metodo", r.Method),
			slog.String("ruta", r.URL.Path),
			slog.Int("estado", respuesta.estado),
			slog.Int64("duracion_ms", time.Since(inicio).Milliseconds()),
		)
	})
}

func nuevoID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type escritor struct {
	http.ResponseWriter
	estado  int
	escrito bool
}

func (e *escritor) WriteHeader(estado int) {
	if !e.escrito {
		e.estado, e.escrito = estado, true
	}
	e.ResponseWriter.WriteHeader(estado)
}

func (e *escritor) Write(datos []byte) (int, error) {
	e.escrito = true
	return e.ResponseWriter.Write(datos)
}

// Unwrap permite que http.ResponseController llegue al escritor original.
func (e *escritor) Unwrap() http.ResponseWriter { return e.ResponseWriter }
