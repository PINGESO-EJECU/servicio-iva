package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5/pgxpool"

	"servicio-iva/internal/api"
	"servicio-iva/internal/config"
	"servicio-iva/internal/service"
	"servicio-iva/internal/servidorhttp"

	_ "time/tzdata"
)

const versionContrato = "0.1.0"

var version = "dev"

func main() {
	exportarOpenAPI := flag.Bool("openapi", false, "Imprime el contrato OpenAPI 3.1 en YAML y termina")
	exportarDemo := flag.Bool("xlsx-demo", false, "Escribe la planilla simulada para la demo web")
	comprobarSalud := flag.Bool("healthcheck", false, "Comprueba la preparación de la API")
	flag.Parse()
	if *comprobarSalud {
		if err := servidorhttp.Comprobar(os.Getenv("API_PORT"), "/readyz"); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := ejecutar(*exportarOpenAPI, *exportarDemo); err != nil {
		log.Fatal(err)
	}
}

func ejecutar(exportarOpenAPI, exportarDemo bool) error {
	if exportarOpenAPI {
		_, contrato := configurarAPI("dev", nil)
		datos, err := contrato.OpenAPI().YAML()
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(datos)
		return err
	}
	if exportarDemo {
		periodos, err := service.ListarPeriodos("", "")
		if err != nil {
			return err
		}
		datos, err := service.GenerarExcel(periodos)
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(datos)
		return err
	}

	cfg, err := config.Cargar()
	if err != nil {
		return err
	}
	baseDatos, err := pgxpool.New(context.Background(), cfg.BaseDatosURL)
	if err != nil {
		return errors.New("DATABASE_URL inválida")
	}
	defer baseDatos.Close()

	mux, _ := configurarAPI(cfg.Entorno, baseDatos.Ping)
	return servidorhttp.Servir(cfg.Puerto, "servicio-iva", version, mux)
}

func configurarAPI(entorno string, comprobarBaseDatos func(context.Context) error) (*http.ServeMux, huma.API) {
	mux := http.NewServeMux()
	configuracion := huma.DefaultConfig("Servicio IVA", versionContrato)
	if entorno == "prod" {
		configuracion.OpenAPIPath = ""
		configuracion.DocsPath = ""
	} else {
		configuracion.OpenAPIPath = "/api/openapi"
		configuracion.DocsPath = "/api/docs"
	}
	contrato := humago.New(mux, configuracion)
	api.RegistrarSalud(contrato, comprobarBaseDatos)
	api.RegistrarPeriodos(contrato)
	return mux, contrato
}
