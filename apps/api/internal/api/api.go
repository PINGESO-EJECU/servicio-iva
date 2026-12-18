// Package api registra los endpoints HTTP del servicio de IVA.
package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"servicio-iva/internal/service"
)

// VersionContrato es la versión del OpenAPI publicado en contracts/openapi.yaml.
const VersionContrato = "0.3.0"

type actorAuditoria = service.Actor

// Dependencias son las piezas que necesita la API.
type Dependencias struct {
	Entorno            string
	Servicio           *service.Servicio
	Verificador        Verificador
	ComprobarBaseDatos func(context.Context) error
}

// Nueva crea el router y el contrato con todos los endpoints.
func Nueva(d Dependencias) (*http.ServeMux, huma.API) {
	mux := http.NewServeMux()
	configuracion := huma.DefaultConfig("Servicio IVA", VersionContrato)
	configuracion.Info.Description = "IVA débito mensual y exportación a Excel (Grupo 7). " +
		"Las ventas llegan desde Registro de venta (Grupo 9) y la sesión desde Identidad (Grupo 6)."
	configuracion.Components.SecuritySchemes = esquemasSeguridad
	if d.Entorno == "prod" {
		configuracion.OpenAPIPath = ""
		configuracion.DocsPath = ""
	} else {
		configuracion.OpenAPIPath = "/api/openapi"
		configuracion.DocsPath = "/api/docs"
	}
	contrato := humago.New(mux, configuracion)
	RegistrarSalud(contrato, d.ComprobarBaseDatos)
	registrarPeriodos(contrato, d)
	registrarExportacion(contrato, d)
	registrarVentas(contrato, d)
	registrarSincronizacion(contrato, d)
	return mux, contrato
}
