// Package ventas consume la API de Registro de venta (Grupo 9) según
// contracts/externos/registro-ventas.yaml.
package ventas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"

	"servicio-iva/internal/registro"
	"servicio-iva/internal/service"
)

// Venta es el esquema Venta de registro-ventas.yaml.
type Venta struct {
	Schema          string           `json:"$schema,omitempty"`
	ID              string           `json:"id"`
	Version         string           `json:"version"`
	VendedorID      string           `json:"vendedor_id"`
	Fecha           time.Time        `json:"fecha"`
	MedioPago       string           `json:"medio_pago"`
	Estado          string           `json:"estado"`
	Total           int64            `json:"total"`
	Detalles        []Detalle        `json:"detalles"`
	CambioPendiente *CambioPendiente `json:"cambio_pendiente,omitempty"`
}

// Detalle es el esquema Detalle de registro-ventas.yaml.
type Detalle struct {
	ProductoID     string `json:"producto_id"`
	Nombre         string `json:"nombre"`
	Cantidad       int32  `json:"cantidad"`
	PrecioUnitario int64  `json:"precio_unitario"`
	CostoUnitario  int64  `json:"costo_unitario"`
	Subtotal       int64  `json:"subtotal"`
}

// CambioPendiente es el esquema CambioPendiente de registro-ventas.yaml.
type CambioPendiente struct {
	Usuario   string `json:"usuario"`
	Borrar    bool   `json:"borrar"`
	Productos []struct {
		ProductoID string `json:"producto_id"`
		Cantidad   int32  `json:"cantidad"`
	} `json:"productos"`
}

var formatoUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Cliente llama a Registro de venta con el JWT del usuario.
type Cliente struct {
	base *url.URL
	http *http.Client
}

var _ service.FuenteVentas = (*Cliente)(nil)

// Nuevo crea el cliente para la URL base del servicio (sin /api).
func Nuevo(base string) (*Cliente, error) {
	destino, err := url.Parse(base)
	if err != nil || destino.Host == "" || (destino.Scheme != "http" && destino.Scheme != "https") || destino.User != nil {
		return nil, errors.New("VENTAS_URL debe ser la URL HTTP de Registro de venta, sin credenciales")
	}
	return &Cliente{base: destino, http: &http.Client{Timeout: 5 * time.Second}}, nil
}

// ListarVentas llama a GET /api/ventas reenviando el JWT como Bearer y el X-Request-Id.
func (c *Cliente) ListarVentas(ctx context.Context, token string, limite, desplazamiento int) ([]service.VentaOrigen, error) {
	destino := c.base.JoinPath("/api/ventas")
	destino.RawQuery = url.Values{
		"limite":         {strconv.Itoa(limite)},
		"desplazamiento": {strconv.Itoa(desplazamiento)},
	}.Encode()
	solicitud, err := http.NewRequestWithContext(ctx, http.MethodGet, destino.String(), nil)
	if err != nil {
		return nil, err
	}
	solicitud.Header.Set("Authorization", "Bearer "+token)
	solicitud.Header.Set("Accept", "application/json")
	if id := registro.RequestID(ctx); id != "" {
		solicitud.Header.Set(registro.Cabecera, id)
	}
	respuesta, err := c.http.Do(solicitud)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", service.ErrVentasNoDisponible, err)
	}
	defer respuesta.Body.Close()
	switch {
	case respuesta.StatusCode == http.StatusUnauthorized || respuesta.StatusCode == http.StatusForbidden:
		return nil, fmt.Errorf("%w: HTTP %d", service.ErrVentasSesionRechazada, respuesta.StatusCode)
	case respuesta.StatusCode >= 500:
		return nil, fmt.Errorf("%w: HTTP %d", service.ErrVentasNoDisponible, respuesta.StatusCode)
	case respuesta.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("%w: HTTP %d", service.ErrVentasRespuestaInvalida, respuesta.StatusCode)
	}

	var ventas []Venta
	if err := json.NewDecoder(io.LimitReader(respuesta.Body, 8<<20)).Decode(&ventas); err != nil {
		return nil, fmt.Errorf("%w: %v", service.ErrVentasRespuestaInvalida, err)
	}
	if len(ventas) > limite {
		return nil, fmt.Errorf("%w: %d ventas para limite=%d", service.ErrVentasRespuestaInvalida, len(ventas), limite)
	}
	origen := make([]service.VentaOrigen, 0, len(ventas))
	for _, v := range ventas {
		if !formatoUUID.MatchString(v.ID) || v.Fecha.IsZero() || v.Estado == "" {
			return nil, fmt.Errorf("%w: venta sin id, fecha o estado", service.ErrVentasRespuestaInvalida)
		}
		origen = append(origen, service.VentaOrigen{ID: v.ID, Fecha: v.Fecha, Estado: v.Estado, Total: v.Total})
	}
	return origen, nil
}
