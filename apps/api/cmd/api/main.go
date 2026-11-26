package main

import (
	"log"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"servicio-iva/internal/api"
)

func main() {
	mux := http.NewServeMux()

	config := huma.DefaultConfig("Servicio IVA", "0.1.0")
	config.OpenAPIPath = "/api/openapi"
	config.DocsPath = "/api/docs"

	humaAPI := humago.New(mux, config)
	api.RegistrarSalud(humaAPI)

	log.Println("servicio escuchando en :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
