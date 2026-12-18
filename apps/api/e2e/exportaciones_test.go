//go:build e2e

package e2e

import (
	"bytes"
	"fmt"
	"mime"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

const rutaExcel = rutaIVA + "/exportaciones"

func TestExportacionIVA(t *testing.T) {
	baseDatos := variable(t, "TEST_DATABASE_URL")
	prepararBase(t, baseDatos)
	ident := prepararIdentidad(t)
	api := arrancarAPI(t, "UTC", "test", baseDatos, ident.URL)
	consultar(t, api+"/readyz", http.StatusOK)
	sembrarPeriodos(t, api, ident)
	token := ident.token("auditor")
	esperado, err := os.ReadFile("testdata/exportaciones.golden.md")
	if err != nil {
		t.Fatal(err)
	}

	var reporte strings.Builder
	fmt.Fprintln(&reporte, "# Exportación de períodos de IVA")
	for _, caso := range []struct{ etiqueta, consulta string }{
		{"Sin filtros", ""},
		{"Desde inclusivo", "?desde=2026-10"},
		{"Hasta inclusivo", "?hasta=2026-10"},
		{"Rango de un mes", "?desde=2026-10&hasta=2026-10"},
		{"Rango sin coincidencias", "?desde=2026-01&hasta=2026-02"},
	} {
		filas := descargarPlanilla(t, api+rutaExcel+caso.consulta, token)
		fmt.Fprintf(&reporte, "\n## %s (200)\n\n- Encabezados: %s.\n", caso.etiqueta, strings.Join(filas[0], ", "))
		if len(filas) == 1 {
			fmt.Fprintln(&reporte, "- Sin períodos.")
		}
		for _, fila := range filas[1:] {
			mes := etiquetasMes[fila[0]]
			if mes == "" {
				t.Fatalf("mes sin el año esperado: %q", fila[0])
			}
			fmt.Fprintf(&reporte, "- %s: neto %s, IVA %s, total %s.\n", mes, fila[1], fila[2], fila[3])
		}
	}

	fmt.Fprint(&reporte, "\n## Filtros rechazados\n\n")
	for _, caso := range []struct{ etiqueta, consulta, detalle string }{
		{"Formato de desde inválido", "?desde=2026-9", "query.desde"},
		{"Mes de hasta inválido", "?hasta=2026-13", "query.hasta"},
		{"Rango invertido", "?desde=2026-11&hasta=2026-09", "desde no puede ser posterior a hasta"},
	} {
		problemaCon(t, api+rutaExcel+caso.consulta, token, http.StatusUnprocessableEntity, caso.detalle)
		fmt.Fprintf(&reporte, "- %s devuelve 422.\n", caso.etiqueta)
	}

	// El operador consulta, pero no exporta: la planilla exige iva:exportar.
	problemaCon(t, api+rutaExcel, ident.token("operador"), http.StatusForbidden, "iva:exportar")
	fmt.Fprintln(&reporte, "- Un operador sin iva:exportar recibe 403.")

	if reporte.String() != string(esperado) {
		t.Fatalf("la exportación difiere del golden\n%s", reporte.String())
	}
}

func descargarPlanilla(t *testing.T, url, token string) [][]string {
	t.Helper()
	cuerpo, cabeceras := consultarCon(t, url, token, http.StatusOK)
	if tipo := cabeceras.Get("Content-Type"); tipo != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Fatalf("tipo de planilla inesperado: %q", tipo)
	}
	disposicion, parametros, err := mime.ParseMediaType(cabeceras.Get("Content-Disposition"))
	if err != nil || disposicion != "attachment" || parametros["filename"] != "resumen-iva.xlsx" {
		t.Fatalf("nombre o disposición inesperados: %v", cabeceras.Get("Content-Disposition"))
	}

	libro, err := excelize.OpenReader(bytes.NewReader(cuerpo))
	if err != nil {
		t.Fatalf("el archivo descargado no es un XLSX válido: %v", err)
	}
	defer libro.Close()
	hoja := libro.GetSheetName(0)
	filas, err := libro.GetRows(hoja, excelize.Options{RawCellValue: true})
	encabezados := []string{"Mes", "Ventas netas", "IVA débito", "Total"}
	if err != nil || len(filas) == 0 || !slices.Equal(filas[0], encabezados) {
		t.Fatalf("encabezados de Excel inesperados: %v (%v)", filas, err)
	}
	for pos, fila := range filas[1:] {
		if len(fila) != len(encabezados) {
			t.Fatalf("la fila %d tiene %d celdas", pos+2, len(fila))
		}
		for col := 1; col < len(fila); col++ {
			celda, err := excelize.CoordinatesToCellName(col+1, pos+2)
			if err != nil {
				t.Fatal(err)
			}
			tipo, err := libro.GetCellType(hoja, celda)
			if err != nil || (tipo != excelize.CellTypeNumber && tipo != excelize.CellTypeUnset) {
				t.Fatalf("%s debe ser numérica, tipo %v: %v", celda, tipo, err)
			}
			if _, err := strconv.ParseInt(fila[col], 10, 64); err != nil {
				t.Fatalf("%s debe guardar un monto entero: %q", celda, fila[col])
			}
			idEstilo, err := libro.GetCellStyle(hoja, celda)
			if err != nil {
				t.Fatal(err)
			}
			estilo, err := libro.GetStyle(idEstilo)
			if err != nil || estilo.CustomNumFmt == nil || *estilo.CustomNumFmt != "[$$-340A]#,##0" {
				t.Fatalf("%s debe tener formato CLP sin decimales", celda)
			}
		}
	}
	return filas
}
