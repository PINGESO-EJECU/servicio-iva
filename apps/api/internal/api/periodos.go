package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

// PeriodoIVA es el resumen de IVA de un mes.
type PeriodoIVA struct {
	Periodo      string `json:"periodo" example:"2026-11" doc:"Mes, formato AAAA-MM"`
	Neto         int64  `json:"neto" example:"7352941" doc:"Ventas netas del mes, en pesos"`
	IVA          int64  `json:"iva" example:"1397059" doc:"IVA débito del mes, en pesos"`
	Total        int64  `json:"total" example:"8750000" doc:"Ventas del mes con IVA, en pesos"`
	IVAAcumulado int64  `json:"ivaAcumulado" example:"4989496" doc:"IVA acumulado del año hasta este mes, en pesos"`
}

// ListarPeriodosInput son los filtros opcionales del listado.
type ListarPeriodosInput struct {
	Desde string `query:"desde" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" example:"2026-01" doc:"Primer mes a incluir (AAAA-MM)"`
	Hasta string `query:"hasta" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$" example:"2026-12" doc:"Último mes a incluir (AAAA-MM)"`
}

// ListarPeriodosOutput es la respuesta del listado.
type ListarPeriodosOutput struct {
	Body struct {
		Periodos []PeriodoIVA `json:"periodos"`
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
	}, func(ctx context.Context, input *ListarPeriodosInput) (*ListarPeriodosOutput, error) {
		if input.Desde != "" && input.Hasta != "" && input.Desde > input.Hasta {
			return nil, huma.Error422UnprocessableEntity("desde no puede ser posterior a hasta")
		}

		out := &ListarPeriodosOutput{}
		out.Body.Periodos = []PeriodoIVA{}
		for _, p := range periodosSimulados {
			if input.Desde != "" && p.Periodo < input.Desde {
				continue
			}
			if input.Hasta != "" && p.Periodo > input.Hasta {
				continue
			}
			out.Body.Periodos = append(out.Body.Periodos, p)
		}
		return out, nil
	})
}

// periodosSimulados reemplaza los datos reales mientras no tengamos la API del Grupo 9.
var periodosSimulados = []PeriodoIVA{
	{Periodo: "2026-09", Neto: 8403361, IVA: 1596639, Total: 10000000, IVAAcumulado: 1596639},
	{Periodo: "2026-10", Neto: 10504202, IVA: 1995798, Total: 12500000, IVAAcumulado: 3592437},
	{Periodo: "2026-11", Neto: 7352941, IVA: 1397059, Total: 8750000, IVAAcumulado: 4989496},
}
