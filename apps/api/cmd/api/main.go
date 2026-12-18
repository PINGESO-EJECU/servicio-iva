package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"servicio-iva/internal/api"
	"servicio-iva/internal/auth"
	"servicio-iva/internal/clientes/ventas"
	"servicio-iva/internal/config"
	"servicio-iva/internal/service"
	"servicio-iva/internal/servidorhttp"
	"servicio-iva/internal/store"

	_ "time/tzdata"
)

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
		_, contrato := api.Nueva(api.Dependencias{Entorno: "dev"})
		datos, err := contrato.OpenAPI().YAML()
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(datos)
		return err
	}
	if exportarDemo {
		datos, err := service.GenerarExcel(service.PeriodosSimulados())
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

	var fuente service.FuenteVentas
	if cfg.VentasURL != "" {
		cliente, err := ventas.Nuevo(cfg.VentasURL)
		if err != nil {
			return err
		}
		fuente = cliente
	}

	mux, _ := api.Nueva(api.Dependencias{
		Entorno:            cfg.Entorno,
		Servicio:           service.Nuevo(store.Nuevo(baseDatos), fuente),
		Verificador:        auth.NuevoVerificador(cfg.AuthJWKSURL, cfg.AuthEmisor, cfg.AuthAudiencia),
		ComprobarBaseDatos: baseDatos.Ping,
	})
	return servidorhttp.Servir(cfg.Puerto, "servicio-iva", version, mux)
}
