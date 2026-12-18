package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

type fuenteFalsa struct {
	ventas  []VentaOrigen
	err     error
	pedidos []int
}

func (f *fuenteFalsa) ListarVentas(_ context.Context, _ string, limite, desplazamiento int) ([]VentaOrigen, error) {
	f.pedidos = append(f.pedidos, desplazamiento)
	if f.err != nil {
		return nil, f.err
	}
	fin := min(desplazamiento+limite, len(f.ventas))
	if desplazamiento >= len(f.ventas) {
		return []VentaOrigen{}, nil
	}
	return f.ventas[desplazamiento:fin], nil
}

func TestSincronizarPaginaYFiltra(t *testing.T) {
	ahora := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	fuente := &fuenteFalsa{}
	for n := range 150 {
		fuente.ventas = append(fuente.ventas, VentaOrigen{
			ID: fmt.Sprintf("00000000-0000-4000-8000-%012d", n), Fecha: ahora.Add(-time.Hour),
			Estado: EstadoConfirmada, Total: 1190,
		})
	}
	fuente.ventas[3].Estado = "rechazada"
	fuente.ventas[4].Total = 0
	fuente.ventas[5].Fecha = ahora.Add(time.Hour)
	repo := &repoFalso{}
	s := Nuevo(repo, fuente)
	s.ahora = func() time.Time { return ahora }

	resultado, err := s.Sincronizar(context.Background(), Actor{UsuarioID: "u"}, "token")
	if err != nil {
		t.Fatal(err)
	}
	if resultado != (ResultadoSincronizacion{Leidas: 150, Nuevas: 147, YaRegistradas: 0, Omitidas: 3}) {
		t.Fatalf("resultado inesperado: %+v", resultado)
	}
	if len(fuente.pedidos) != 2 || fuente.pedidos[0] != 0 || fuente.pedidos[1] != TamanoPagina {
		t.Fatalf("paginación inesperada: %v", fuente.pedidos)
	}
	if v := repo.sincronizadas[0]; v.Neto != 1000 || v.IVA != 190 || v.Periodo != "2026-12" {
		t.Fatalf("venta sincronizada sin IVA calculado: %+v", v)
	}
}

func TestSincronizarErrores(t *testing.T) {
	if _, err := Nuevo(&repoFalso{}, nil).Sincronizar(context.Background(), Actor{}, "t"); !errors.Is(err, ErrVentasNoConfigurado) {
		t.Fatalf("se esperaba ErrVentasNoConfigurado, llegó %v", err)
	}
	repo := &repoFalso{}
	s := Nuevo(repo, &fuenteFalsa{err: ErrVentasNoDisponible})
	if _, err := s.Sincronizar(context.Background(), Actor{}, "t"); !errors.Is(err, ErrVentasNoDisponible) {
		t.Fatalf("se esperaba ErrVentasNoDisponible, llegó %v", err)
	}
	if len(repo.sincronizadas) != 0 {
		t.Fatal("una falla del proveedor no debe guardar ventas a medias")
	}
}
