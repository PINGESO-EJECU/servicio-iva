package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"servicio-iva/internal/service"
)

const tipoExcel = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

type ExportarPeriodosOutput struct {
	Tipo        string `header:"Content-Type"`
	Disposicion string `header:"Content-Disposition" doc:"Descarga con nombre resumen-iva.xlsx"`
	Cache       string `header:"Cache-Control"`
	Body        []byte
}

func registrarExportacion(a huma.API) {
	huma.Register(a, huma.Operation{
		OperationID: "exportar-periodos-iva",
		Method:      http.MethodGet,
		Path:        "/api/periodos-iva/exportaciones",
		Summary:     "Descarga los períodos de IVA en Excel",
		Description: "Exporta Mes (AAAA-MM), Ventas netas, IVA débito y Total. Los importes son enteros en pesos chilenos.",
		Tags:        []string{"IVA"},
		Errors:      []int{http.StatusUnprocessableEntity, http.StatusInternalServerError},
		Responses: map[string]*huma.Response{
			"200": {
				Description: "Libro Excel XLSX con los períodos seleccionados",
				Content: map[string]*huma.MediaType{
					tipoExcel: {Schema: &huma.Schema{Extensions: map[string]any{"contentMediaType": tipoExcel}}},
				},
			},
		},
	}, func(ctx context.Context, input *ListarPeriodosInput) (*ExportarPeriodosOutput, error) {
		periodos, err := seleccionarPeriodos(input)
		if err != nil {
			return nil, err
		}
		archivo, err := service.GenerarExcel(periodos)
		if err != nil {
			slog.ErrorContext(ctx, "error generando planilla de IVA", "error", err)
			return nil, huma.Error500InternalServerError("No se pudo generar el archivo Excel")
		}
		return &ExportarPeriodosOutput{
			Tipo: tipoExcel, Disposicion: `attachment; filename="resumen-iva.xlsx"`,
			Cache: "no-store", Body: archivo,
		}, nil
	})
}
