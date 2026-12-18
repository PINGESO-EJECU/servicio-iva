package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

// Config guarda la configuración del servicio.
type Config struct {
	Puerto       string
	Entorno      string         // dev, test o prod
	Zona         *time.Location // zona horaria para armar los períodos del IVA
	BaseDatosURL string

	// Identidad (Grupo 6)
	AuthJWKSURL   string // AUTH_JWKS_URL, p. ej. http://backend:8080/.well-known/jwks.json
	AuthEmisor    string // AUTH_ISSUER, por defecto base-tecnica-grupo6
	AuthAudiencia string // AUTH_AUDIENCE, opcional: si se define, el token debe incluirla en aud

	// Registro de venta (Grupo 9). Opcional: sin ella, la sincronización responde 503.
	VentasURL string // VENTAS_URL, p. ej. http://backend-ventas:8080
}

// Cargar lee la configuración desde variables de entorno.
// Si faltan variables, devuelve un error que las nombra todas.
func Cargar() (Config, error) {
	var faltan []string

	leer := func(nombre string) string {
		valor := strings.TrimSpace(os.Getenv(nombre))
		if valor == "" {
			faltan = append(faltan, nombre)
		}
		return valor
	}

	puerto := leer("API_PORT")
	entorno := leer("API_ENV")
	tz := leer("TZ")
	baseDatosURL := leer("DATABASE_URL")
	jwksURL := leer("AUTH_JWKS_URL")

	if len(faltan) > 0 {
		return Config{}, fmt.Errorf("faltan variables de entorno: %s", strings.Join(faltan, ", "))
	}

	if entorno != "dev" && entorno != "test" && entorno != "prod" {
		return Config{}, fmt.Errorf("API_ENV debe ser dev, test o prod (llegó %q)", entorno)
	}

	zona, err := time.LoadLocation(tz)
	if err != nil {
		return Config{}, fmt.Errorf("TZ inválida %q: %w", tz, err)
	}

	destino, err := url.Parse(jwksURL)
	if err != nil || destino.Host == "" || (destino.Scheme != "http" && destino.Scheme != "https") || destino.User != nil {
		return Config{}, fmt.Errorf("AUTH_JWKS_URL debe ser la URL HTTP del JWKS de Identidad, sin credenciales")
	}

	emisor := strings.TrimSpace(os.Getenv("AUTH_ISSUER"))
	if emisor == "" {
		emisor = "base-tecnica-grupo6"
	}

	ventasURL := strings.TrimSpace(os.Getenv("VENTAS_URL"))
	if ventasURL != "" {
		destino, err := url.Parse(ventasURL)
		if err != nil || destino.Host == "" || (destino.Scheme != "http" && destino.Scheme != "https") || destino.User != nil {
			return Config{}, fmt.Errorf("VENTAS_URL debe ser la URL HTTP de Registro de venta, sin credenciales (o quedar vacía)")
		}
	}

	return Config{
		VentasURL: ventasURL,
		Puerto:    puerto, Entorno: entorno, Zona: zona, BaseDatosURL: baseDatosURL,
		AuthJWKSURL: jwksURL, AuthEmisor: emisor, AuthAudiencia: strings.TrimSpace(os.Getenv("AUTH_AUDIENCE")),
	}, nil
}
