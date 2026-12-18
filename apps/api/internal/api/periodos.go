package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"servicio-iva/internal/auth"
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

var erroresSesion = []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusServiceUnavailable}

func registrarPeriodos(a huma.API, d Dependencias) {
	huma.Register(a, huma.Operation{
		OperationID: "listar-periodos-iva",
		Method:      http.MethodGet,
		Path:        "/api/periodos-iva",
		Summary:     "Lista el IVA por mes",
		Description: "Para cada mes con ventas vigentes devuelve ventas netas, IVA débito, total e IVA acumulado del año. " +
			"Lee PostgreSQL. Requiere el permiso `" + auth.PermisoConsultar + "`.",
		Tags:        []string{"IVA"},
		Security:    requiereSesion,
		Middlewares: protegido(a, d.Verificador, auth.PermisoConsultar),
		Errors:      append([]int{http.StatusUnprocessableEntity, http.StatusInternalServerError}, erroresSesion...),
	}, func(ctx context.Context, input *ListarPeriodosInput) (*ListarPeriodosOutput, error) {
		periodos, err := seleccionarPeriodos(ctx, d.Servicio, input)
		if err != nil {
			return nil, err
		}
		out := &ListarPeriodosOutput{}
		out.Body.Periodos = periodos
		return out, nil
	})
}

func seleccionarPeriodos(ctx context.Context, s *service.Servicio, input *ListarPeriodosInput) ([]service.PeriodoIVA, error) {
	periodos, err := s.ListarPeriodos(ctx, input.Desde, input.Hasta)
	if errors.Is(err, service.ErrRangoInvertido) {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}
	if err != nil {
		slog.ErrorContext(ctx, "error consultando períodos de IVA", "error", err)
		return nil, huma.Error500InternalServerError("No se pudieron consultar los períodos de IVA")
	}
	return periodos, nil
}
