package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Estados de una venta para el IVA.
const (
	EstadoVigente = "vigente"
	EstadoAnulada = "anulada"
)

var (
	// ErrVentaDuplicada: la venta ya se registró con otra Idempotency-Key.
	ErrVentaDuplicada = errors.New("la venta ya está registrada")
	// ErrClaveReutilizada: la Idempotency-Key ya se usó con otra solicitud.
	ErrClaveReutilizada = errors.New("la Idempotency-Key ya se usó con otra solicitud")
	// ErrVentaNoEncontrada: no existe la venta pedida.
	ErrVentaNoEncontrada = errors.New("la venta no existe")
	// ErrFechaFutura: la fecha de la venta está en el futuro.
	ErrFechaFutura = errors.New("la fecha de la venta no puede estar en el futuro")
)

// Venta es una venta registrada con su IVA ya calculado.
type Venta struct {
	VentaID string    `json:"ventaId" format:"uuid" doc:"Identificador de la venta en Registro de venta"`
	Fecha   time.Time `json:"fecha" doc:"Fecha y hora de la venta (RFC 3339)"`
	Periodo string    `json:"periodo" example:"2026-11" doc:"Mes tributario en hora de Chile, AAAA-MM"`
	Total   int64     `json:"total" example:"11990" doc:"Total con IVA incluido, en pesos"`
	Neto    int64     `json:"neto" example:"10076" doc:"Monto neto, en pesos"`
	IVA     int64     `json:"iva" example:"1914" doc:"IVA débito (19 %), en pesos"`
	Estado  string    `json:"estado" enum:"vigente,anulada" doc:"Las ventas anuladas no suman IVA"`
}

// NuevaVenta son los datos que llegan desde Registro de venta.
type NuevaVenta struct {
	VentaID string
	Fecha   time.Time
	Total   int64
}

// Actor identifica quién hace la operación, para la auditoría.
type Actor struct {
	UsuarioID string
	RequestID string
}

// Repositorio es lo que el servicio necesita de la base de datos.
type Repositorio interface {
	ResumirPeriodos(ctx context.Context, desde, hasta string) ([]PeriodoIVA, error)
	RegistrarVenta(ctx context.Context, actor Actor, clave, huella string, venta Venta) (Venta, bool, error)
	ObtenerVenta(ctx context.Context, ventaID string) (Venta, error)
	AnularVenta(ctx context.Context, actor Actor, ventaID, motivo string) (Venta, error)
	// GuardarSincronizadas agrega las ventas que no existan y devuelve cuántas eran nuevas.
	GuardarSincronizadas(ctx context.Context, actor Actor, ventas []Venta) (int, error)
}

// Servicio aplica las reglas del IVA sobre el repositorio.
type Servicio struct {
	repo   Repositorio
	fuente FuenteVentas
	ahora  func() time.Time
}

// Nuevo crea el servicio. fuente puede ser nil si Registro de venta no está configurado.
func Nuevo(repo Repositorio, fuente FuenteVentas) *Servicio {
	return &Servicio{repo: repo, fuente: fuente, ahora: time.Now}
}

// ListarPeriodos resume el IVA por mes con filtros AAAA-MM opcionales e inclusivos.
func (s *Servicio) ListarPeriodos(ctx context.Context, desde, hasta string) ([]PeriodoIVA, error) {
	if err := ValidarRango(desde, hasta); err != nil {
		return nil, err
	}
	return s.repo.ResumirPeriodos(ctx, desde, hasta)
}

// RegistrarVenta calcula el IVA de la venta y la guarda una sola vez por Idempotency-Key.
// El booleano indica que la respuesta es una repetición de una solicitud anterior.
func (s *Servicio) RegistrarVenta(ctx context.Context, actor Actor, clave string, nueva NuevaVenta) (Venta, bool, error) {
	if nueva.Fecha.After(s.ahora().Add(5 * time.Minute)) {
		return Venta{}, false, ErrFechaFutura
	}
	venta := calcularVenta(nueva)
	return s.repo.RegistrarVenta(ctx, actor, clave, huella(venta), venta)
}

func calcularVenta(nueva NuevaVenta) Venta {
	neto, iva := CalcularIVA(nueva.Total)
	return Venta{
		VentaID: strings.ToLower(nueva.VentaID),
		Fecha:   nueva.Fecha.UTC(),
		Periodo: PeriodoDe(nueva.Fecha),
		Total:   nueva.Total,
		Neto:    neto,
		IVA:     iva,
		Estado:  EstadoVigente,
	}
}

// ObtenerVenta devuelve una venta registrada.
func (s *Servicio) ObtenerVenta(ctx context.Context, ventaID string) (Venta, error) {
	return s.repo.ObtenerVenta(ctx, strings.ToLower(ventaID))
}

// AnularVenta deja la venta fuera del IVA. Anular dos veces no cambia nada.
func (s *Servicio) AnularVenta(ctx context.Context, actor Actor, ventaID, motivo string) (Venta, error) {
	return s.repo.AnularVenta(ctx, actor, strings.ToLower(ventaID), strings.TrimSpace(motivo))
}

// huella resume el cuerpo de la solicitud para detectar una clave reutilizada con otros datos.
func huella(v Venta) string {
	suma := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d", v.VentaID, v.Fecha.Format(time.RFC3339Nano), v.Total)))
	return hex.EncodeToString(suma[:])
}
