package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"
)

// EmisorPrueba imita a Identidad para pruebas y para la demo local: crea una llave Ed25519 en
// memoria, publica su JWKS y firma tokens con los mismos reclamos que el Grupo 6.
// La llave privada nunca sale del proceso ni se guarda en disco.
type EmisorPrueba struct {
	Kid     string
	privada ed25519.PrivateKey
	publica ed25519.PublicKey
}

// NuevoEmisorPrueba genera una llave nueva.
func NuevoEmisorPrueba(kid string) (*EmisorPrueba, error) {
	publica, privada, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &EmisorPrueba{Kid: kid, privada: privada, publica: publica}, nil
}

// JWKS es el handler de /.well-known/jwks.json.
func (e *EmisorPrueba) JWKS() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kty": "OKP", "crv": "Ed25519", "alg": "EdDSA", "use": "sig", "kid": e.Kid,
			"x": base64.RawURLEncoding.EncodeToString(e.publica),
		}}})
	})
}

// Reclamos de un token de prueba.
type Reclamos struct {
	Emisor    string
	Usuario   string
	Rol       string
	Permisos  []string
	Audiencia []string
	Expira    time.Time
}

// Firmar crea un JWT EdDSA con los reclamos dados.
func (e *EmisorPrueba) Firmar(r Reclamos) string {
	cabecera, _ := json.Marshal(map[string]string{"alg": "EdDSA", "typ": "JWT", "kid": e.Kid})
	permisos := r.Permisos
	if permisos == nil {
		permisos = []string{}
	}
	carga := map[string]any{
		"iss": r.Emisor, "sub": r.Usuario, "rol": r.Rol, "permisos": permisos,
		"correo": r.Rol + "@iva.test", "nombre": "Cuenta " + r.Rol,
		"iat": time.Now().Unix(), "exp": r.Expira.Unix(),
	}
	if len(r.Audiencia) > 0 {
		carga["aud"] = r.Audiencia
	}
	cuerpo, _ := json.Marshal(carga)
	firmado := base64.RawURLEncoding.EncodeToString(cabecera) + "." + base64.RawURLEncoding.EncodeToString(cuerpo)
	return firmado + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(e.privada, []byte(firmado)))
}

// TokenDeRol firma un token válido por una hora con los permisos de la matriz para ese rol.
func (e *EmisorPrueba) TokenDeRol(rol, usuario string, audiencia ...string) string {
	return e.Firmar(Reclamos{
		Emisor: EmisorIdentidad, Usuario: usuario, Rol: rol, Permisos: PermisosPorRol[rol],
		Audiencia: audiencia, Expira: time.Now().Add(time.Hour),
	})
}
