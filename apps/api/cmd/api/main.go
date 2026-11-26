package main

import (
	"log"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"servicio-iva/internal/api"
	"servicio-iva/internal/config"

	_ "time/tzdata"
)

func main() {
	cfg, err := config.Cargar()
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	humaCfg := huma.DefaultConfig("Servicio IVA", "0.1.0")
	if cfg.Entorno == "prod" {
		// En prod no se publican ni la documentación ni el contrato.
		humaCfg.OpenAPIPath = ""
		humaCfg.DocsPath = ""
	} else {
		humaCfg.OpenAPIPath = "/api/openapi"
		humaCfg.DocsPath = "/api/docs"
	}

	humaAPI := humago.New(mux, humaCfg)
	api.RegistrarSalud(humaAPI)
	api.RegistrarPeriodos(humaAPI)

	log.Println("servicio escuchando en :" + cfg.Puerto)
	log.Fatal(http.ListenAndServe(":"+cfg.Puerto, mux))
}
