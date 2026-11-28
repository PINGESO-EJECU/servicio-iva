package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"servicio-iva/internal/service"
)

// ListarPeriodosInput son los filtros opcionales del listado.
type ListarPeriodosInput struct {
	Desde string `query:"desde" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" example:"2026-01" doc:"Primer mes a incluir (AAAA-MM)"`
	Hasta string `query:"hasta" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" example:"2026-12" doc:"Último mes a incluir (AAAA-MM)"`
}

// ListarPeriodosOutput es la respuesta del listado.
type ListarPeriodosOutput struct {
	Body struct {
		Periodos []service.PeriodoIVA `json:"periodos"`
	}
}

// RegistrarPeriodos agrega los endpoints de períodos de IVA.
func RegistrarPeriodos(a huma.API) {
	huma.Register(a, huma.Operation{
		OperationID: "listar-periodos-iva",
		Method:      http.MethodGet,
		Path:        "/api/periodos-iva",
		Summary:     "Lista el IVA por mes",
		Description: "Para cada mes devuelve ventas netas, IVA débito, total e IVA acumulado del año. Por ahora responde datos simulados.",
		Tags:        []string{"IVA"},
	}, func(_ context.Context, input *ListarPeriodosInput) (*ListarPeriodosOutput, error) {
		periodos, err := seleccionarPeriodos(input)
		if err != nil {
			return nil, err
		}
		out := &ListarPeriodosOutput{}
		out.Body.Periodos = periodos
		return out, nil
	})
	registrarExportacion(a)
}

func seleccionarPeriodos(input *ListarPeriodosInput) ([]service.PeriodoIVA, error) {
	periodos, err := service.ListarPeriodos(input.Desde, input.Hasta)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}
	return periodos, nil
}
