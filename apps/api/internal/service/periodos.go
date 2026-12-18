package service

import (
	_ "embed"
	"encoding/json"
	"errors"
)

// ErrRangoInvertido indica que el filtro desde es posterior a hasta.
var ErrRangoInvertido = errors.New("desde no puede ser posterior a hasta")

// PeriodoIVA es el resumen de IVA de un mes.
type PeriodoIVA struct {
	Periodo      string `json:"periodo" example:"2026-11" doc:"Mes, formato AAAA-MM"`
	Neto         int64  `json:"neto" example:"7352941" doc:"Ventas netas del mes, en pesos"`
	IVA          int64  `json:"iva" example:"1397059" doc:"IVA débito del mes, en pesos"`
	Total        int64  `json:"total" example:"8750000" doc:"Ventas del mes con IVA, en pesos"`
	IVAAcumulado int64  `json:"ivaAcumulado" example:"4989496" doc:"IVA acumulado del año hasta este mes, en pesos"`
}

// ValidarRango comprueba que un rango AAAA-MM opcional no esté invertido.
func ValidarRango(desde, hasta string) error {
	if desde != "" && hasta != "" && desde > hasta {
		return ErrRangoInvertido
	}
	return nil
}

// Los mismos datos se usan en la demo web (MSW) y en la planilla de ejemplo.
//
//go:embed periodos-simulados.json
var jsonPeriodosSimulados []byte

var periodosSimulados = cargarPeriodosSimulados()

func cargarPeriodosSimulados() []PeriodoIVA {
	var datos struct {
		Periodos []PeriodoIVA `json:"periodos"`
	}
	if err := json.Unmarshal(jsonPeriodosSimulados, &datos); err != nil {
		panic("datos simulados de IVA inválidos: " + err.Error())
	}
	return datos.Periodos
}

// PeriodosSimulados devuelve los períodos de la demo. La API ya no los usa: lee PostgreSQL.
func PeriodosSimulados() []PeriodoIVA {
	return append([]PeriodoIVA(nil), periodosSimulados...)
}
