package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// SaludOutput es la respuesta del endpoint de salud.
type SaludOutput struct {
	Body struct {
		Estado string `json:"estado" example:"ok" doc:"Estado del servicio"`
	}
}

// RegistrarSalud agrega los endpoints de salud a la API.
func RegistrarSalud(a huma.API) {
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
}
