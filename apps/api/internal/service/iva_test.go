package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCalcularIVA(t *testing.T) {
	for _, caso := range []struct{ total, neto, iva int64 }{
		{11990, 10076, 1914},
		{1190, 1000, 190},
		{1, 1, 0},
		{100, 84, 16},
		{10000000, 8403361, 1596639},
		{MontoMaximo, 840336134454, 159663865546},
	} {
		neto, iva := CalcularIVA(caso.total)
		if neto != caso.neto || iva != caso.iva || neto+iva != caso.total {
			t.Errorf("CalcularIVA(%d) = %d, %d; se esperaba %d, %d", caso.total, neto, iva, caso.neto, caso.iva)
		}
	}
}

func TestPeriodoEnHoraDeChile(t *testing.T) {
	for _, caso := range []struct{ fecha, periodo string }{
		{"2026-10-01T02:30:00Z", "2026-09"}, // 30 de septiembre, 23:30 en Santiago
		{"2026-10-01T03:00:00Z", "2026-10"},
		{"2026-07-01T03:59:00Z", "2026-06"}, // invierno, UTC-4
		{"2026-12-31T23:00:00-03:00", "2026-12"},
	} {
		fecha, err := time.Parse(time.RFC3339, caso.fecha)
		if err != nil {
			t.Fatal(err)
		}
		if periodo := PeriodoDe(fecha); periodo != caso.periodo {
			t.Errorf("PeriodoDe(%s) = %s, se esperaba %s", caso.fecha, periodo, caso.periodo)
		}
	}
}

func TestValidarRango(t *testing.T) {
	if err := ValidarRango("2026-11", "2026-09"); !errors.Is(err, ErrRangoInvertido) {
		t.Fatalf("se esperaba ErrRangoInvertido, llegó %v", err)
	}
	for _, rango := range [][2]string{{"", ""}, {"2026-01", ""}, {"", "2026-01"}, {"2026-05", "2026-05"}} {
		if err := ValidarRango(rango[0], rango[1]); err != nil {
			t.Fatalf("rango %v rechazado: %v", rango, err)
		}
	}
}

type repoFalso struct {
	venta         Venta
	huella        string
	sincronizadas []Venta
}

func (r *repoFalso) ResumirPeriodos(context.Context, string, string) ([]PeriodoIVA, error) {
	return nil, nil
}
func (r *repoFalso) RegistrarVenta(_ context.Context, _ Actor, _, huella string, v Venta) (Venta, bool, error) {
	r.venta, r.huella = v, huella
	return v, false, nil
}
func (r *repoFalso) ObtenerVenta(context.Context, string) (Venta, error) { return r.venta, nil }
func (r *repoFalso) AnularVenta(context.Context, Actor, string, string) (Venta, error) {
	return r.venta, nil
}
func (r *repoFalso) GuardarSincronizadas(_ context.Context, _ Actor, ventas []Venta) (int, error) {
	r.sincronizadas = append(r.sincronizadas, ventas...)
	return len(ventas), nil
}

func TestRegistrarVentaCalculaYNormaliza(t *testing.T) {
	repo := &repoFalso{}
	s := Nuevo(repo, nil)
	s.ahora = func() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) }
	fecha := time.Date(2026, 10, 1, 2, 30, 0, 0, time.UTC)
	venta, _, err := s.RegistrarVenta(context.Background(), Actor{}, "clave", NuevaVenta{
		VentaID: "0F8FAD5B-D9CB-469F-A165-70867728950E", Fecha: fecha, Total: 11990,
	})
	if err != nil {
		t.Fatal(err)
	}
	if venta.VentaID != "0f8fad5b-d9cb-469f-a165-70867728950e" || venta.Periodo != "2026-09" ||
		venta.Neto != 10076 || venta.IVA != 1914 || venta.Estado != EstadoVigente || repo.huella == "" {
		t.Fatalf("venta inesperada: %+v", venta)
	}
	_, _, err = s.RegistrarVenta(context.Background(), Actor{}, "otra", NuevaVenta{
		VentaID: venta.VentaID, Fecha: s.ahora().Add(time.Hour), Total: 1,
	})
	if !errors.Is(err, ErrFechaFutura) {
		t.Fatalf("se esperaba ErrFechaFutura, llegó %v", err)
	}
	if _, err := s.ListarPeriodos(context.Background(), "2026-12", "2026-01"); !errors.Is(err, ErrRangoInvertido) {
		t.Fatalf("se esperaba ErrRangoInvertido, llegó %v", err)
	}
}
