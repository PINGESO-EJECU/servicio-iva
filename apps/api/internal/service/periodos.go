package service

import (
	_ "embed"
	"encoding/json"
	"errors"
)

// PeriodoIVA es el resumen de IVA de un mes.
type PeriodoIVA struct {
	Periodo      string `json:"periodo" example:"2026-11" doc:"Mes, formato AAAA-MM"`
	Neto         int64  `json:"neto" example:"7352941" doc:"Ventas netas del mes, en pesos"`
	IVA          int64  `json:"iva" example:"1397059" doc:"IVA débito del mes, en pesos"`
	Total        int64  `json:"total" example:"8750000" doc:"Ventas del mes con IVA, en pesos"`
	IVAAcumulado int64  `json:"ivaAcumulado" example:"4989496" doc:"IVA acumulado del año hasta este mes, en pesos"`
}

// Los mismos datos se usan en la demo mientras se integra Registro de venta.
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

// ListarPeriodos selecciona un rango inclusivo con filtros AAAA-MM opcionales.
func ListarPeriodos(desde, hasta string) ([]PeriodoIVA, error) {
	if desde != "" && hasta != "" && desde > hasta {
		return nil, errors.New("desde no puede ser posterior a hasta")
	}

	periodos := make([]PeriodoIVA, 0, len(periodosSimulados))
	for _, periodo := range periodosSimulados {
		if (desde != "" && periodo.Periodo < desde) || (hasta != "" && periodo.Periodo > hasta) {
			continue
		}
		periodos = append(periodos, periodo)
	}
	return periodos, nil
}
