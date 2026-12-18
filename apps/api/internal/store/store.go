// Package store guarda y consulta el IVA en PostgreSQL con pgx.
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"servicio-iva/internal/service"
)

// Store implementa service.Repositorio sobre PostgreSQL.
type Store struct {
	pool *pgxpool.Pool
}

// Nuevo crea el store con un pool ya abierto.
func Nuevo(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

var _ service.Repositorio = (*Store)(nil)

// El IVA acumulado se calcula por año calendario sobre todos los meses, y después se filtra:
// así un filtro desde=2026-10 conserva el acumulado de enero a octubre.
const consultaPeriodos = `
WITH mensual AS (
    SELECT periodo, SUM(neto)::bigint AS neto, SUM(iva)::bigint AS iva, SUM(total)::bigint AS total
    FROM ventas_iva
    WHERE estado = 'vigente'
    GROUP BY periodo
), acumulado AS (
    SELECT periodo, neto, iva, total,
           SUM(iva) OVER (PARTITION BY left(periodo, 4) ORDER BY periodo)::bigint AS iva_acumulado
    FROM mensual
)
SELECT periodo, neto, iva, total, iva_acumulado
FROM acumulado
WHERE ($1::text = '' OR periodo >= $1::text) AND ($2::text = '' OR periodo <= $2::text)
ORDER BY periodo`

// ResumirPeriodos suma las ventas vigentes por mes.
func (s *Store) ResumirPeriodos(ctx context.Context, desde, hasta string) ([]service.PeriodoIVA, error) {
	filas, err := s.pool.Query(ctx, consultaPeriodos, desde, hasta)
	if err != nil {
		return nil, fmt.Errorf("consultar períodos: %w", err)
	}
	periodos, err := pgx.CollectRows(filas, func(fila pgx.CollectableRow) (service.PeriodoIVA, error) {
		var p service.PeriodoIVA
		err := fila.Scan(&p.Periodo, &p.Neto, &p.IVA, &p.Total, &p.IVAAcumulado)
		return p, err
	})
	if err != nil {
		return nil, fmt.Errorf("leer períodos: %w", err)
	}
	if periodos == nil {
		periodos = []service.PeriodoIVA{}
	}
	return periodos, nil
}

const columnasVenta = `venta_id::text, fecha, periodo, total, neto, iva, estado`

func leerVenta(fila pgx.Row) (service.Venta, error) {
	var v service.Venta
	err := fila.Scan(&v.VentaID, &v.Fecha, &v.Periodo, &v.Total, &v.Neto, &v.IVA, &v.Estado)
	if errors.Is(err, pgx.ErrNoRows) {
		return v, service.ErrVentaNoEncontrada
	}
	v.Fecha = v.Fecha.UTC()
	return v, err
}

// RegistrarVenta guarda la venta, su fila de auditoría y la respuesta de la Idempotency-Key
// en una sola transacción. Si la clave ya existe con la misma huella devuelve la respuesta
// guardada (true). Dos solicitudes simultáneas con la misma clave se ordenan en la clave
// primaria de idempotencia: la segunda espera a la primera y luego lee su respuesta.
func (s *Store) RegistrarVenta(ctx context.Context, actor service.Actor, clave, huella string, v service.Venta) (service.Venta, bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return service.Venta{}, false, fmt.Errorf("iniciar transacción: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	nueva, err := tx.Exec(ctx, `
		INSERT INTO idempotencia (usuario_id, clave, huella) VALUES ($1, $2, $3)
		ON CONFLICT (usuario_id, clave) DO NOTHING`, actor.UsuarioID, clave, huella)
	if err != nil {
		return service.Venta{}, false, fmt.Errorf("reservar Idempotency-Key: %w", err)
	}
	if nueva.RowsAffected() == 0 {
		var huellaGuardada string
		var respuesta []byte
		err := tx.QueryRow(ctx, `SELECT huella, respuesta FROM idempotencia WHERE usuario_id = $1 AND clave = $2`,
			actor.UsuarioID, clave).Scan(&huellaGuardada, &respuesta)
		if err != nil {
			return service.Venta{}, false, fmt.Errorf("leer Idempotency-Key: %w", err)
		}
		if huellaGuardada != huella || respuesta == nil {
			return service.Venta{}, false, service.ErrClaveReutilizada
		}
		var anterior service.Venta
		if err := json.Unmarshal(respuesta, &anterior); err != nil {
			return service.Venta{}, false, fmt.Errorf("leer respuesta guardada: %w", err)
		}
		return anterior, true, nil
	}

	insertada, err := tx.Exec(ctx, `
		INSERT INTO ventas_iva (venta_id, fecha, periodo, total, neto, iva, registrada_por)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (venta_id) DO NOTHING`,
		v.VentaID, v.Fecha, v.Periodo, v.Total, v.Neto, v.IVA, actor.UsuarioID)
	if err != nil {
		return service.Venta{}, false, fmt.Errorf("guardar venta: %w", err)
	}
	if insertada.RowsAffected() == 0 {
		return service.Venta{}, false, service.ErrVentaDuplicada
	}
	if err := auditar(ctx, tx, actor, "venta.registrada", v.VentaID,
		map[string]any{"periodo": v.Periodo, "total": v.Total, "iva": v.IVA}); err != nil {
		return service.Venta{}, false, err
	}
	respuesta, err := json.Marshal(v)
	if err != nil {
		return service.Venta{}, false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE idempotencia SET respuesta = $3::jsonb WHERE usuario_id = $1 AND clave = $2`,
		actor.UsuarioID, clave, string(respuesta)); err != nil {
		return service.Venta{}, false, fmt.Errorf("guardar respuesta idempotente: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return service.Venta{}, false, fmt.Errorf("confirmar transacción: %w", err)
	}
	return v, false, nil
}

// ObtenerVenta lee una venta por su identificador.
func (s *Store) ObtenerVenta(ctx context.Context, ventaID string) (service.Venta, error) {
	return leerVenta(s.pool.QueryRow(ctx, `SELECT `+columnasVenta+` FROM ventas_iva WHERE venta_id = $1::uuid`, ventaID))
}

// AnularVenta marca la venta como anulada y lo audita. Si ya estaba anulada no hace nada
// (la operación es idempotente por su propio estado).
func (s *Store) AnularVenta(ctx context.Context, actor service.Actor, ventaID, motivo string) (service.Venta, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return service.Venta{}, fmt.Errorf("iniciar transacción: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	v, err := leerVenta(tx.QueryRow(ctx, `
		UPDATE ventas_iva
		SET estado = 'anulada', anulada_por = $2, anulada_en = now(), motivo_anulacion = $3
		WHERE venta_id = $1::uuid AND estado = 'vigente'
		RETURNING `+columnasVenta, ventaID, actor.UsuarioID, motivo))
	if errors.Is(err, service.ErrVentaNoEncontrada) {
		// No había una venta vigente: o no existe, o ya estaba anulada.
		return leerVenta(tx.QueryRow(ctx, `SELECT `+columnasVenta+` FROM ventas_iva WHERE venta_id = $1::uuid`, ventaID))
	}
	if err != nil {
		return service.Venta{}, fmt.Errorf("anular venta: %w", err)
	}
	if err := auditar(ctx, tx, actor, "venta.anulada", ventaID,
		map[string]any{"periodo": v.Periodo, "motivo": motivo}); err != nil {
		return service.Venta{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return service.Venta{}, fmt.Errorf("confirmar transacción: %w", err)
	}
	return v, nil
}

func auditar(ctx context.Context, tx pgx.Tx, actor service.Actor, accion, ventaID string, detalle map[string]any) error {
	datos, err := json.Marshal(detalle)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO auditoria (usuario_id, accion, venta_id, request_id, detalle)
		VALUES ($1, $2, NULLIF($3, '')::uuid, NULLIF($4, ''), $5::jsonb)`,
		actor.UsuarioID, accion, ventaID, actor.RequestID, string(datos))
	if err != nil {
		return fmt.Errorf("registrar auditoría: %w", err)
	}
	return nil
}

// GuardarSincronizadas agrega en una transacción las ventas que todavía no existan, con una fila
// de auditoría por cada venta nueva y una con el resumen de la sincronización.
func (s *Store) GuardarSincronizadas(ctx context.Context, actor service.Actor, ventas []service.Venta) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("iniciar transacción: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	nuevas := 0
	for _, v := range ventas {
		insertada, err := tx.Exec(ctx, `
			INSERT INTO ventas_iva (venta_id, fecha, periodo, total, neto, iva, registrada_por)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (venta_id) DO NOTHING`,
			v.VentaID, v.Fecha, v.Periodo, v.Total, v.Neto, v.IVA, actor.UsuarioID)
		if err != nil {
			return 0, fmt.Errorf("guardar venta sincronizada: %w", err)
		}
		if insertada.RowsAffected() == 0 {
			continue
		}
		nuevas++
		if err := auditar(ctx, tx, actor, "venta.sincronizada", v.VentaID,
			map[string]any{"periodo": v.Periodo, "total": v.Total, "iva": v.IVA, "origen": "registro-ventas"}); err != nil {
			return 0, err
		}
	}
	if err := auditar(ctx, tx, actor, "ventas.sincronizacion", "",
		map[string]any{"confirmadas": len(ventas), "nuevas": nuevas}); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("confirmar transacción: %w", err)
	}
	return nuevas, nil
}
