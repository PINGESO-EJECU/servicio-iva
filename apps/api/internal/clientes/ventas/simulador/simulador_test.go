package simulador

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
)

const contrato = "../../../../../../contracts/externos/registro-ventas.yaml"

// esquema lee del contrato las propiedades y los campos obligatorios de un esquema. El contrato
// del Grupo 9 lo genera Huma con un formato fijo, así que basta con leer la indentación.
func esquema(t *testing.T, nombre string) (propiedades, obligatorios []string) {
	t.Helper()
	datos, err := os.ReadFile(contrato)
	if err != nil {
		t.Fatal(err)
	}
	lector := bufio.NewScanner(bytes.NewReader(datos))
	dentro, seccion := false, ""
	for lector.Scan() {
		linea := lector.Text()
		switch {
		case linea == "    "+nombre+":":
			dentro = true
		case dentro && len(linea) > 4 && linea[4] != ' ':
			sort.Strings(propiedades)
			sort.Strings(obligatorios)
			return propiedades, obligatorios
		case dentro && (linea == "      properties:" || linea == "      required:"):
			seccion = strings.TrimSuffix(strings.TrimSpace(linea), ":")
		case dentro && strings.HasPrefix(linea, "      ") && !strings.HasPrefix(linea, "       "):
			seccion = ""
		case dentro && seccion == "properties" && strings.HasPrefix(linea, "        ") && !strings.HasPrefix(linea, "         "):
			propiedades = append(propiedades, strings.TrimSuffix(strings.TrimSpace(linea), ":"))
		case dentro && seccion == "required" && strings.HasPrefix(linea, "        - "):
			obligatorios = append(obligatorios, strings.TrimPrefix(linea, "        - "))
		}
	}
	t.Fatalf("no se encontró el esquema %s en %s", nombre, contrato)
	return nil, nil
}

func claves(m map[string]json.RawMessage) []string {
	lista := make([]string, 0, len(m))
	for k := range m {
		lista = append(lista, k)
	}
	sort.Strings(lista)
	return lista
}

func comprobar(t *testing.T, nombre string, objeto json.RawMessage) {
	t.Helper()
	propiedades, obligatorios := esquema(t, nombre)
	var campos map[string]json.RawMessage
	if err := json.Unmarshal(objeto, &campos); err != nil {
		t.Fatal(err)
	}
	for _, campo := range claves(campos) {
		if !slices.Contains(propiedades, campo) {
			t.Errorf("%s: el campo %q no existe en el contrato (additionalProperties: false)", nombre, campo)
		}
	}
	for _, campo := range obligatorios {
		if _, ok := campos[campo]; !ok {
			t.Errorf("%s: falta el campo obligatorio %q", nombre, campo)
		}
	}
	if nombre == "Venta" {
		var detalles []json.RawMessage
		_ = json.Unmarshal(campos["detalles"], &detalles)
		for _, d := range detalles {
			comprobar(t, "Detalle", d)
		}
		if cambio, ok := campos["cambio_pendiente"]; ok {
			comprobar(t, "CambioPendiente", cambio)
		}
	}
}

// TestVentasCumplenElContrato falla si el simulador se aleja del contrato del Grupo 9.
func TestVentasCumplenElContrato(t *testing.T) {
	ventas := Ventas()
	if len(ventas) < 5 {
		t.Fatalf("el simulador necesita varias ventas, tiene %d", len(ventas))
	}
	for _, venta := range ventas {
		comprobar(t, "Venta", venta)
		var v struct {
			Total    int64
			Detalles []struct{ Subtotal int64 }
		}
		if err := json.Unmarshal(venta, &v); err != nil {
			t.Fatal(err)
		}
		suma := int64(0)
		for _, d := range v.Detalles {
			suma += d.Subtotal
		}
		if suma != v.Total {
			t.Errorf("el total %d no es la suma de los subtotales %d", v.Total, suma)
		}
	}
}

func TestHandlerComoElContrato(t *testing.T) {
	servidor := httptest.NewServer(Handler())
	defer servidor.Close()
	pedir := func(ruta, token string) *http.Response {
		t.Helper()
		solicitud, _ := http.NewRequest(http.MethodGet, servidor.URL+ruta, nil)
		if token != "" {
			solicitud.Header.Set("Authorization", "Bearer "+token)
		}
		respuesta, err := http.DefaultClient.Do(solicitud)
		if err != nil {
			t.Fatal(err)
		}
		return respuesta
	}
	if r := pedir("/api/ventas", ""); r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("sin sesión se esperaba 401, llegó %d", r.StatusCode)
	}
	if r := pedir("/api/ventas?limite=101", "t"); r.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("limite=101 debe ser 422, llegó %d", r.StatusCode)
	}
	r := pedir("/api/ventas?limite=2&desplazamiento=1", "t")
	var pagina []struct{ ID string }
	if err := json.NewDecoder(r.Body).Decode(&pagina); err != nil || len(pagina) != 2 ||
		pagina[0].ID != "9a9a0000-0000-4000-a000-000000000002" || pagina[1].ID != "9a9a0000-0000-4000-a000-000000000003" {
		t.Fatalf("página inesperada: %v %+v", err, pagina)
	}
	if r := pedir("/api/ventas/9a9a0000-0000-4000-a000-000000000004", "t"); r.StatusCode != http.StatusOK {
		t.Fatalf("consultar una venta debe ser 200, llegó %d", r.StatusCode)
	}
	if r := pedir("/api/ventas/9a9a0000-0000-4000-a000-0000000000ff", "t"); r.StatusCode != http.StatusNotFound {
		t.Fatalf("una venta inexistente debe ser 404, llegó %d", r.StatusCode)
	}
}
