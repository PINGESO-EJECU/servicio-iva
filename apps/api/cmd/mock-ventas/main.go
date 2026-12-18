// mock-ventas imita Registro de venta (Grupo 9) para desarrollo y demos, con las ventas del
// simulador y las rutas GET /api/ventas y GET /api/ventas/{id} de su contrato.
//
//	go run ./cmd/mock-ventas
//	VENTAS_URL=http://host.docker.internal:5198  (backend en Docker)
package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"time"

	"servicio-iva/internal/clientes/ventas/simulador"
)

func main() {
	direccion := flag.String("escuchar", "0.0.0.0:5198", "Dirección donde responder como Registro de venta")
	flag.Parse()
	escucha, err := net.Listen("tcp", *direccion)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Registro de venta simulado en http://%s/api/ventas (%d ventas)", escucha.Addr(), len(simulador.Ventas()))
	servidor := &http.Server{Handler: simulador.Handler(), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(servidor.Serve(escucha))
}
