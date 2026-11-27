package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"servicio-iva/internal/api"
	"servicio-iva/internal/config"

	_ "time/tzdata"
)

func main() {
	exportarOpenAPI := flag.Bool("openapi", false, "Imprime el contrato OpenAPI 3.1 en YAML y termina")
	flag.Parse()

	mux := http.NewServeMux()

	humaCfg := huma.DefaultConfig("Servicio IVA", "0.1.0")
	humaCfg.OpenAPIPath = "/api/openapi"
	humaCfg.DocsPath = "/api/docs"

	humaAPI := humago.New(mux, humaCfg)
	api.RegistrarSalud(humaAPI)
	api.RegistrarPeriodos(humaAPI)

	if *exportarOpenAPI {
		bytesYAML, err := humaAPI.OpenAPI().YAML()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(string(bytesYAML))
		os.Exit(0)
	}

	cfg, err := config.Cargar()
	if err != nil {
		log.Fatal(err)
	}

	if cfg.Entorno == "prod" {
		// En prod no se publican ni la documentación ni el contrato.
		humaCfg.OpenAPIPath = ""
		humaCfg.DocsPath = ""
		mux = http.NewServeMux()
		humaAPI = humago.New(mux, humaCfg)
		api.RegistrarSalud(humaAPI)
		api.RegistrarPeriodos(humaAPI)
	}

	log.Println("servicio escuchando en :" + cfg.Puerto)
	log.Fatal(http.ListenAndServe(":"+cfg.Puerto, mux))
}
