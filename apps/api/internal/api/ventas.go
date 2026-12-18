package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"servicio-iva/internal/auth"
	"servicio-iva/internal/service"
)

// RegistrarVentaInput es una venta confirmada en Registro de venta (Grupo 9).
type RegistrarVentaInput struct {
	Clave string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"128" doc:"Clave única por intento. Repetir la misma solicitud con la misma clave devuelve la misma respuesta sin duplicar la venta"`
	Body  struct {
		VentaID string    `json:"ventaId" format:"uuid" doc:"id de la venta en Registro de venta"`
		Fecha   time.Time `json:"fecha" doc:"fecha de la venta en Registro de venta (RFC 3339)"`
		Total   int64     `json:"total" minimum:"1" maximum:"1000000000000" example:"11990" doc:"total con IVA incluido, en pesos"`
	}
}

// VentaOutput devuelve la venta con su IVA calculado.
type VentaOutput struct {
	Status   int
	Repetida bool `header:"Idempotent-Replayed" doc:"true si es la respuesta guardada de una solicitud anterior con la misma Idempotency-Key"`
	Body     service.Venta
}

// VentaInput identifica una venta.
type VentaInput struct {
	VentaID string `path:"ventaId" format:"uuid" doc:"id de la venta"`
}

// AnularVentaInput anula una venta.
type AnularVentaInput struct {
	VentaID string `path:"ventaId" format:"uuid" doc:"id de la venta"`
	Body    struct {
		Motivo string `json:"motivo" minLength:"3" maxLength:"200" example:"Venta anulada en Registro de venta" doc:"motivo que queda en la auditoría"`
	}
}

func registrarVentas(a huma.API, d Dependencias) {
	huma.Register(a, huma.Operation{
		OperationID:   "registrar-venta-iva",
		Method:        http.MethodPost,
		Path:          "/api/ventas-iva",
		Summary:       "Registra una venta para el IVA",
		Description:   "Calcula neto e IVA (19 % incluido) y el mes tributario en hora de Chile. Guarda la venta y una fila de auditoría. Requiere `" + auth.PermisoOperar + "` e `Idempotency-Key`.",
		Tags:          []string{"Ventas"},
		DefaultStatus: http.StatusCreated,
		Security:      requiereSesion,
		Middlewares:   protegido(a, d.Verificador, auth.PermisoOperar),
		Errors: append([]int{http.StatusConflict, http.StatusUnprocessableEntity, http.StatusInternalServerError},
			erroresSesion...),
	}, func(ctx context.Context, input *RegistrarVentaInput) (*VentaOutput, error) {
		venta, repetida, err := d.Servicio.RegistrarVenta(ctx, actorDe(ctx), input.Clave, service.NuevaVenta{
			VentaID: input.Body.VentaID, Fecha: input.Body.Fecha, Total: input.Body.Total,
		})
		if err != nil {
			return nil, traducirError(ctx, err)
		}
		return &VentaOutput{Status: http.StatusCreated, Repetida: repetida, Body: venta}, nil
	})

	huma.Register(a, huma.Operation{
		OperationID: "consultar-venta-iva",
		Method:      http.MethodGet,
		Path:        "/api/ventas-iva/{ventaId}",
		Summary:     "Consulta una venta registrada",
		Description: "Requiere `" + auth.PermisoConsultar + "`.",
		Tags:        []string{"Ventas"},
		Security:    requiereSesion,
		Middlewares: protegido(a, d.Verificador, auth.PermisoConsultar),
		Errors:      append([]int{http.StatusNotFound, http.StatusInternalServerError}, erroresSesion...),
	}, func(ctx context.Context, input *VentaInput) (*VentaOutput, error) {
		venta, err := d.Servicio.ObtenerVenta(ctx, input.VentaID)
		if err != nil {
			return nil, traducirError(ctx, err)
		}
		return &VentaOutput{Status: http.StatusOK, Body: venta}, nil
	})

	huma.Register(a, huma.Operation{
		OperationID: "anular-venta-iva",
		Method:      http.MethodPost,
		Path:        "/api/ventas-iva/{ventaId}/anulacion",
		Summary:     "Anula una venta",
		Description: "La venta deja de sumar IVA y queda una fila de auditoría. Anular otra vez no cambia nada " +
			"(idempotente por estado). Requiere `" + auth.PermisoOperar + "`.",
		Tags:        []string{"Ventas"},
		Security:    requiereSesion,
		Middlewares: protegido(a, d.Verificador, auth.PermisoOperar),
		Errors:      append([]int{http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusInternalServerError}, erroresSesion...),
	}, func(ctx context.Context, input *AnularVentaInput) (*VentaOutput, error) {
		venta, err := d.Servicio.AnularVenta(ctx, actorDe(ctx), input.VentaID, input.Body.Motivo)
		if err != nil {
			return nil, traducirError(ctx, err)
		}
		return &VentaOutput{Status: http.StatusOK, Body: venta}, nil
	})
}

// SincronizacionOutput resume la sincronización con Registro de venta.
type SincronizacionOutput struct {
	Body service.ResultadoSincronizacion
}

func registrarSincronizacion(a huma.API, d Dependencias) {
	huma.Register(a, huma.Operation{
		OperationID: "sincronizar-ventas-iva",
		Method:      http.MethodPost,
		Path:        "/api/ventas-iva/sincronizacion",
		Summary:     "Trae las ventas confirmadas de Registro de venta",
		Description: "Recorre `GET /api/ventas` de Registro de venta (Grupo 9) reenviando la sesión del usuario, que también " +
			"necesita `ventas:consultar`, y guarda para el IVA las ventas confirmadas que falten, con auditoría. Repetirla no " +
			"duplica ventas. Requiere `" + auth.PermisoOperar + "`.",
		Tags:        []string{"Ventas"},
		Security:    requiereSesion,
		Middlewares: protegido(a, d.Verificador, auth.PermisoOperar),
		Errors:      append([]int{http.StatusBadGateway, http.StatusInternalServerError}, erroresSesion...),
	}, func(ctx context.Context, _ *struct{}) (*SincronizacionOutput, error) {
		resultado, err := d.Servicio.Sincronizar(ctx, actorDe(ctx), tokenDe(ctx))
		if err != nil {
			return nil, traducirError(ctx, err)
		}
		return &SincronizacionOutput{Body: resultado}, nil
	})
}

// traducirError convierte los errores del servicio en problemas RFC 9457.
func traducirError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, service.ErrVentaDuplicada):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, service.ErrClaveReutilizada), errors.Is(err, service.ErrFechaFutura):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, service.ErrVentaNoEncontrada):
		return huma.Error404NotFound(err.Error())
	case errors.Is(err, service.ErrVentasNoConfigurado), errors.Is(err, service.ErrVentasNoDisponible):
		slog.WarnContext(ctx, "Registro de venta no disponible", "error", err)
		return huma.Error503ServiceUnavailable(primeraLinea(err))
	case errors.Is(err, service.ErrVentasSesionRechazada), errors.Is(err, service.ErrVentasRespuestaInvalida):
		slog.WarnContext(ctx, "respuesta inválida de Registro de venta", "error", err)
		return huma.Error502BadGateway(primeraLinea(err))
	default:
		slog.ErrorContext(ctx, "error en operación de ventas", "error", err)
		return huma.Error500InternalServerError("No se pudo completar la operación")
	}
}

// primeraLinea devuelve solo el mensaje del error conocido, sin el detalle interno (URL, causa).
func primeraLinea(err error) string {
	for _, conocido := range []error{service.ErrVentasNoConfigurado, service.ErrVentasNoDisponible,
		service.ErrVentasSesionRechazada, service.ErrVentasRespuestaInvalida} {
		if errors.Is(err, conocido) {
			return conocido.Error()
		}
	}
	return "No se pudo completar la operación"
}
