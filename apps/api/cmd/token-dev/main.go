// token-dev imita a Identidad (Grupo 6) para probar el servicio sin levantar su stack.
//
// Publica un JWKS en http://127.0.0.1:5199/.well-known/jwks.json e imprime un token por rol de la
// matriz de permisos. La llave se genera en memoria al arrancar y muere con el proceso, así que los
// tokens solo sirven mientras este programa esté abierto. Es solo para desarrollo y demos.
//
//	go run ./cmd/token-dev
//	AUTH_JWKS_URL=http://host.docker.internal:5199/.well-known/jwks.json  (backend en Docker)
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"servicio-iva/internal/auth"
)

func main() {
	direccion := flag.String("escuchar", "0.0.0.0:5199", "Dirección donde publicar el JWKS")
	audiencia := flag.String("audiencia", "iva", "Valor de aud en los tokens (vacío para omitirlo)")
	flag.Parse()

	emisor, err := auth.NuevoEmisorPrueba("token-dev-" + time.Now().Format("150405"))
	if err != nil {
		log.Fatal(err)
	}
	var aud []string
	if *audiencia != "" {
		aud = []string{*audiencia}
	}
	escucha, err := net.Listen("tcp", *direccion)
	if err != nil {
		log.Fatal(err)
	}
	roles := make([]string, 0, len(auth.PermisosPorRol))
	for rol := range auth.PermisosPorRol {
		roles = append(roles, rol)
	}
	slices.Sort(roles)
	fmt.Println("JWKS de prueba en http://" + escucha.Addr().String() + "/.well-known/jwks.json")
	fmt.Println("Tokens válidos por 8 horas (emisor " + auth.EmisorIdentidad + "):")
	for n, rol := range roles {
		token := emisor.Firmar(auth.Reclamos{
			Emisor: auth.EmisorIdentidad, Usuario: fmt.Sprintf("00000000-0000-4000-8000-%012d", n+1),
			Rol: rol, Permisos: auth.PermisosPorRol[rol], Audiencia: aud, Expira: time.Now().Add(8 * time.Hour),
		})
		fmt.Printf("\n%s (%s)\n%s\n", strings.ToUpper(rol), strings.Join(auth.PermisosPorRol[rol], ", "), token)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /.well-known/jwks.json", emisor.JWKS())
	servidor := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(servidor.Serve(escucha))
}
