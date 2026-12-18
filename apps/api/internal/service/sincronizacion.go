package service

import (
	"context"
	"errors"
	"time"
)

// EstadoConfirmada es el estado de Registro de venta (Grupo 9) que suma IVA.
const EstadoConfirmada = "confirmada"

// TamanoPagina es el máximo que acepta GET /api/ventas en limite.
const TamanoPagina = 100

// maximoPaginas evita un ciclo sin fin si el proveedor pagina mal (10.000 ventas por llamada).
const maximoPaginas = 100

var (
	// ErrVentasNoConfigurado: falta VENTAS_URL.
	ErrVentasNoConfigurado = errors.New("Registro de venta no está configurado")
	// ErrVentasNoDisponible: Registro de venta no respondió a tiempo o falló.
	ErrVentasNoDisponible = errors.New("Registro de venta no responde")
	// ErrVentasSesionRechazada: Registro de venta rechazó el token reenviado (401/403).
	ErrVentasSesionRechazada = errors.New("Registro de venta rechazó la sesión")
	// ErrVentasRespuestaInvalida: la respuesta no cumple el contrato.
	ErrVentasRespuestaInvalida = errors.New("Registro de venta respondió fuera de su contrato")
)

// VentaOrigen son los campos del esquema Venta de Registro de venta que necesita el IVA.
type VentaOrigen struct {
	ID     string
	Fecha  time.Time
	Estado string
	Total  int64
}

// FuenteVentas lee las ventas del proveedor. token es el JWT del usuario, que se reenvía.
type FuenteVentas interface {
	ListarVentas(ctx context.Context, token string, limite, desplazamiento int) ([]VentaOrigen, error)
}

// ResultadoSincronizacion resume una sincronización.
type ResultadoSincronizacion struct {
	Leidas        int `json:"leidas" doc:"ventas leídas desde Registro de venta"`
	Nuevas        int `json:"nuevas" doc:"ventas confirmadas que se agregaron al IVA"`
	YaRegistradas int `json:"yaRegistradas" doc:"ventas confirmadas que ya estaban registradas"`
	Omitidas      int `json:"omitidas" doc:"ventas que no suman IVA (no confirmadas, sin monto o con fecha futura)"`
}

// Sincronizar trae las ventas confirmadas de Registro de venta y las guarda para el IVA.
// Repetirla no duplica nada: cada venta se identifica por su id.
func (s *Servicio) Sincronizar(ctx context.Context, actor Actor, token string) (ResultadoSincronizacion, error) {
	if s.fuente == nil {
		return ResultadoSincronizacion{}, ErrVentasNoConfigurado
	}
	var resultado ResultadoSincronizacion
	var ventas []Venta
	for pagina := 0; pagina < maximoPaginas; pagina++ {
		lote, err := s.fuente.ListarVentas(ctx, token, TamanoPagina, pagina*TamanoPagina)
		if err != nil {
			return ResultadoSincronizacion{}, err
		}
		resultado.Leidas += len(lote)
		for _, origen := range lote {
			if origen.Estado != EstadoConfirmada || origen.Total < 1 || origen.Total > MontoMaximo ||
				origen.Fecha.After(s.ahora().Add(5*time.Minute)) {
				resultado.Omitidas++
				continue
			}
			ventas = append(ventas, calcularVenta(NuevaVenta{VentaID: origen.ID, Fecha: origen.Fecha, Total: origen.Total}))
		}
		if len(lote) < TamanoPagina {
			break
		}
	}
	nuevas, err := s.repo.GuardarSincronizadas(ctx, actor, ventas)
	if err != nil {
		return ResultadoSincronizacion{}, err
	}
	resultado.Nuevas = nuevas
	resultado.YaRegistradas = len(ventas) - nuevas
	return resultado, nil
}
