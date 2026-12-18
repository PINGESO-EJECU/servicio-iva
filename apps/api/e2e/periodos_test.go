//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
)

const rutaIVA = "/api/periodos-iva"

var etiquetasMes = map[string]string{
	"2026-09": "mes 1",
	"2026-10": "mes 2",
	"2026-11": "mes 3",
}

func TestPeriodosIVA(t *testing.T) {
	baseDatos := variable(t, "TEST_DATABASE_URL")
	prepararBase(t, baseDatos)
	ident := prepararIdentidad(t)
	sembrarPeriodos(t, arrancarAPI(t, "UTC", "test", baseDatos, ident.URL), ident)
	token := ident.token("auditor")
	esperado, err := os.ReadFile("testdata/periodos.golden.md")
	if err != nil {
		t.Fatal(err)
	}

	for _, zona := range []string{"America/Santiago", "UTC", "Pacific/Auckland"} {
		t.Run(zona, func(t *testing.T) {
			api := arrancarAPI(t, zona, "test", baseDatos, ident.URL)
			consultar(t, api+"/readyz", http.StatusOK)
			var reporte strings.Builder
			fmt.Fprintln(&reporte, "# Filtros de períodos de IVA")

			for _, caso := range []struct{ etiqueta, consulta string }{
				{"Sin filtros", ""},
				{"Desde inclusivo", "?desde=2026-10"},
				{"Hasta inclusivo", "?hasta=2026-10"},
				{"Rango de un mes", "?desde=2026-10&hasta=2026-10"},
				{"Rango sin coincidencias", "?desde=2026-01&hasta=2026-02"},
			} {
				anotarPeriodos(t, &reporte, api+rutaIVA+caso.consulta, token, caso.etiqueta)
			}
			for _, caso := range []struct{ etiqueta, consulta, detalle string }{
				{"Formato de desde inválido", "?desde=2026-9", "query.desde"},
				{"Mes de hasta inválido", "?hasta=2026-13", "query.hasta"},
				{"Rango invertido", "?desde=2026-11&hasta=2026-09", "desde no puede ser posterior a hasta"},
			} {
				problemaCon(t, api+rutaIVA+caso.consulta, token, http.StatusUnprocessableEntity, caso.detalle)
				fmt.Fprintf(&reporte, "\n- %s devuelve 422.\n", caso.etiqueta)
			}
			anotarPeriodos(t, &reporte, api+rutaIVA+"?desde=2026-11", token, "Consulta posterior al rechazo")
			if reporte.String() != string(esperado) {
				t.Fatalf("el reporte difiere del golden\n%s", reporte.String())
			}
		})
	}
}

func anotarPeriodos(t *testing.T, reporte *strings.Builder, url, token, etiqueta string) {
	t.Helper()
	cuerpo, _ := consultarCon(t, url, token, http.StatusOK)
	var datos struct {
		Periodos []struct {
			Periodo      string
			Neto         int64
			IVA          int64
			Total        int64
			IVAAcumulado int64
		}
	}
	if err := json.Unmarshal(cuerpo, &datos); err != nil || datos.Periodos == nil {
		t.Fatalf("se esperaba un arreglo de períodos: %s", cuerpo)
	}
	fmt.Fprintf(reporte, "\n## %s (200)\n\n", etiqueta)
	if len(datos.Periodos) == 0 {
		fmt.Fprintln(reporte, "- Lista vacía.")
	}
	for _, periodo := range datos.Periodos {
		mes := etiquetasMes[periodo.Periodo]
		if mes == "" {
			t.Fatalf("período inesperado: %s", periodo.Periodo)
		}
		fmt.Fprintf(reporte, "- %s: neto %d, IVA %d, total %d, acumulado %d.\n",
			mes, periodo.Neto, periodo.IVA, periodo.Total, periodo.IVAAcumulado)
	}
}
