package config

import (
	"fmt"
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

	return Config{Puerto: puerto, Entorno: entorno, Zona: zona, BaseDatosURL: baseDatosURL}, nil
}
