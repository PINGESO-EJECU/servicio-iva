package service

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

// GenerarExcel escribe los períodos seleccionados sin recalcular sus montos.
func GenerarExcel(periodos []PeriodoIVA) ([]byte, error) {
	libro := excelize.NewFile()
	defer libro.Close()
	hoja := libro.GetSheetName(0)
	encabezados := []string{"Mes", "Ventas netas", "IVA débito", "Total"}
	if err := libro.SetSheetRow(hoja, "A1", &encabezados); err != nil {
		return nil, err
	}
	if err := libro.SetColWidth(hoja, "A", "D", 18); err != nil {
		return nil, err
	}

	for indice, periodo := range periodos {
		fila := []any{periodo.Periodo, periodo.Neto, periodo.IVA, periodo.Total}
		if err := libro.SetSheetRow(hoja, fmt.Sprintf("A%d", indice+2), &fila); err != nil {
			return nil, err
		}
	}
	if len(periodos) > 0 {
		// 340A es el identificador de configuración regional de español de Chile.
		formatoPesos := "[$$-340A]#,##0"
		estilo, err := libro.NewStyle(&excelize.Style{CustomNumFmt: &formatoPesos})
		if err != nil {
			return nil, err
		}
		if err := libro.SetCellStyle(hoja, "B2", fmt.Sprintf("D%d", len(periodos)+1), estilo); err != nil {
			return nil, err
		}
	}
	archivo, err := libro.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return archivo.Bytes(), nil
}
