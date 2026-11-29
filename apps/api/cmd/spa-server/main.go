package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	"servicio-iva/internal/servidorhttp"
)

var version = "dev"

func main() {
	puerto := flag.String("puerto", "8080", "Puerto HTTP del servidor web")
	directorio := flag.String("directorio", "/srv", "Directorio con la aplicación compilada")
	comprobarSalud := flag.Bool("healthcheck", false, "Comprueba la salud del servidor web")
	flag.Parse()
	if *comprobarSalud {
		if err := servidorhttp.Comprobar(*puerto, "/healthz"); err != nil {
			log.Fatal(err)
		}
		return
	}
	handler, err := configurarWeb(os.DirFS(*directorio), os.Getenv("BACKEND_URL"))
	if err != nil {
		log.Fatal(err)
	}
	if err := servidorhttp.Servir(*puerto, "web-iva", version, handler); err != nil {
		log.Fatal(err)
	}
}

func configurarWeb(archivos fs.FS, urlBackend string) (http.Handler, error) {
	destino, err := url.Parse(urlBackend)
	if err != nil || destino.Host == "" || (destino.Scheme != "http" && destino.Scheme != "https") || destino.User != nil {
		return nil, errors.New("BACKEND_URL debe ser la URL HTTP del backend, sin credenciales")
	}
	if indice, err := fs.Stat(archivos, "index.html"); err != nil || indice.IsDir() {
		return nil, errors.New("falta index.html de la aplicación web")
	}

	mux := http.NewServeMux()
	proxy := &httputil.ReverseProxy{
		Rewrite: func(peticion *httputil.ProxyRequest) {
			peticion.SetURL(destino)
			peticion.SetXForwarded()
		},
		ErrorHandler: responderErrorProxy,
	}
	consultarAPI := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancelar()
		proxy.ServeHTTP(w, r.WithContext(ctx))
	})
	mux.Handle("/api", consultarAPI)
	mux.Handle("/api/", consultarAPI)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.Handle("/", servirSPA(archivos))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		mux.ServeHTTP(w, r)
	}), nil
}

func servirSPA(archivos fs.FS) http.Handler {
	estaticos := http.FileServerFS(archivos)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
			return
		}
		recurso := strings.HasPrefix(r.URL.Path, "/assets/")
		nombre := strings.TrimPrefix(r.URL.Path, "/")
		if informacion, err := fs.Stat(archivos, nombre); err == nil && !informacion.IsDir() {
			if recurso {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "no-cache")
			}
			estaticos.ServeHTTP(w, r)
			return
		}
		if recurso || path.Ext(r.URL.Path) != "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		copia := r.Clone(r.Context())
		copia.URL.Path, copia.URL.RawPath = "/", ""
		estaticos.ServeHTTP(w, copia)
	})
}

func responderErrorProxy(w http.ResponseWriter, r *http.Request, _ error) {
	estado := http.StatusBadGateway
	if errors.Is(r.Context().Err(), context.DeadlineExceeded) {
		estado = http.StatusGatewayTimeout
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(estado)
	_ = json.NewEncoder(w).Encode(map[string]any{"status": estado, "title": http.StatusText(estado)})
}
