package api

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

// SaludOutput es la respuesta del endpoint de salud.
type SaludOutput struct {
	Body struct {
		Estado string `json:"estado" example:"ok" doc:"Estado del servicio"`
	}
}

// RegistrarSalud agrega los endpoints de salud a la API.
func RegistrarSalud(a huma.API, comprobarBaseDatos func(context.Context) error) {
	huma.Register(a, huma.Operation{
		OperationID: "salud-vivo",
		Method:      http.MethodGet,
		Path:        "/healthz",
		Summary:     "El proceso está vivo",
		Tags:        []string{"Salud"},
	}, func(ctx context.Context, input *struct{}) (*SaludOutput, error) {
		out := &SaludOutput{}
		out.Body.Estado = "ok"
		return out, nil
	})

	huma.Register(a, huma.Operation{
		OperationID: "salud-listo",
		Method:      http.MethodGet,
		Path:        "/readyz",
		Summary:     "PostgreSQL acepta conexiones",
		Tags:        []string{"Salud"},
		Errors:      []int{http.StatusServiceUnavailable},
	}, func(ctx context.Context, input *struct{}) (*SaludOutput, error) {
		consulta, cancelar := context.WithTimeout(ctx, 2*time.Second)
		defer cancelar()
		if comprobarBaseDatos == nil || comprobarBaseDatos(consulta) != nil {
			return nil, huma.Error503ServiceUnavailable("PostgreSQL no está disponible")
		}
		out := &SaludOutput{}
		out.Body.Estado = "ok"
		return out, nil
	})
}
