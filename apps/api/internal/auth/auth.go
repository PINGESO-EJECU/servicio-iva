// Package auth valida el JWT de sesión que emite Identidad (Grupo 6).
//
// El token viaja en la cookie "sesion" (o como Bearer). Se firma con EdDSA (Ed25519) y la llave
// pública se obtiene del JWKS en AUTH_JWKS_URL. Se valida firma, emisor, vencimiento, audiencia
// (si se configura) y que exista el usuario; el permiso de cada endpoint lo revisa la API.
// Se usa solo la biblioteca estándar para no sumar dependencias.
package auth

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// EmisorIdentidad es el iss de los tokens del Grupo 6.
const EmisorIdentidad = "base-tecnica-grupo6"

// Permisos del servicio de IVA (formato recurso:accion, como en Identidad).
const (
	PermisoConsultar = "iva:consultar"
	PermisoExportar  = "iva:exportar"
	PermisoOperar    = "iva:operar"
)

// PermisosPorRol es la matriz que proponemos a Identidad para su tabla roles_permisos.
// Las pruebas de acceso usan esta misma tabla.
var PermisosPorRol = map[string][]string{
	"administrador": {PermisoConsultar, PermisoExportar, PermisoOperar},
	"operador":      {PermisoConsultar, PermisoOperar},
	"auditor":       {PermisoConsultar, PermisoExportar},
	"invitado":      {},
}

var (
	// ErrTokenInvalido: firma, emisor, audiencia o vencimiento no válidos (HTTP 401).
	ErrTokenInvalido = errors.New("token de sesión inválido")
	// ErrIdentidadNoDisponible: no se pudo leer el JWKS (HTTP 503).
	ErrIdentidadNoDisponible = errors.New("identidad no disponible")
)

// Sesion son los datos del usuario autenticado.
type Sesion struct {
	UsuarioID string
	Correo    string
	Nombre    string
	Rol       string
	Permisos  []string
	Expira    time.Time
}

// Tiene indica si la sesión incluye un permiso.
func (s Sesion) Tiene(permiso string) bool {
	return slices.Contains(s.Permisos, permiso)
}

// Verificador valida tokens con las llaves del JWKS, que guarda en memoria.
type Verificador struct {
	jwksURL   string
	emisor    string
	audiencia string
	cliente   *http.Client
	ahora     func() time.Time

	mu           sync.Mutex
	llaves       map[string]ed25519.PublicKey
	ultimoIntent time.Time
}

// NuevoVerificador crea un verificador. audiencia vacía desactiva la revisión de aud.
func NuevoVerificador(jwksURL, emisor, audiencia string) *Verificador {
	return &Verificador{
		jwksURL:   jwksURL,
		emisor:    emisor,
		audiencia: audiencia,
		cliente:   &http.Client{Timeout: 5 * time.Second},
		ahora:     time.Now,
	}
}

// Una llave desconocida obliga a releer el JWKS, pero como máximo cada este intervalo,
// para que un token con kid inventado no sirva para saturar a Identidad.
const esperaEntreLecturas = 10 * time.Second

type cabecera struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
}

type reclamos struct {
	Iss      string          `json:"iss"`
	Sub      string          `json:"sub"`
	Aud      json.RawMessage `json:"aud"`
	Exp      *float64        `json:"exp"`
	Correo   string          `json:"correo"`
	Nombre   string          `json:"nombre"`
	Rol      string          `json:"rol"`
	Permisos []string        `json:"permisos"`
}

// Verificar valida el token y devuelve la sesión.
func (v *Verificador) Verificar(ctx context.Context, token string) (Sesion, error) {
	partes := strings.Split(token, ".")
	if len(partes) != 3 || len(token) > 8192 {
		return Sesion{}, fmt.Errorf("%w: formato", ErrTokenInvalido)
	}
	var cab cabecera
	if err := decodificar(partes[0], &cab); err != nil || cab.Alg != "EdDSA" || cab.Kid == "" {
		return Sesion{}, fmt.Errorf("%w: cabecera o algoritmo", ErrTokenInvalido)
	}
	firma, err := base64.RawURLEncoding.DecodeString(partes[2])
	if err != nil {
		return Sesion{}, fmt.Errorf("%w: firma", ErrTokenInvalido)
	}
	llave, err := v.llave(ctx, cab.Kid)
	if err != nil {
		return Sesion{}, err
	}
	if !ed25519.Verify(llave, []byte(partes[0]+"."+partes[1]), firma) {
		return Sesion{}, fmt.Errorf("%w: firma", ErrTokenInvalido)
	}

	var r reclamos
	if err := decodificar(partes[1], &r); err != nil {
		return Sesion{}, fmt.Errorf("%w: reclamos", ErrTokenInvalido)
	}
	if r.Iss != v.emisor {
		return Sesion{}, fmt.Errorf("%w: emisor", ErrTokenInvalido)
	}
	if r.Exp == nil || !v.ahora().Before(time.Unix(int64(*r.Exp), 0)) {
		return Sesion{}, fmt.Errorf("%w: vencido", ErrTokenInvalido)
	}
	if strings.TrimSpace(r.Sub) == "" {
		return Sesion{}, fmt.Errorf("%w: sin usuario", ErrTokenInvalido)
	}
	if v.audiencia != "" && !contieneAudiencia(r.Aud, v.audiencia) {
		return Sesion{}, fmt.Errorf("%w: audiencia", ErrTokenInvalido)
	}
	return Sesion{
		UsuarioID: r.Sub, Correo: r.Correo, Nombre: r.Nombre, Rol: r.Rol,
		Permisos: r.Permisos, Expira: time.Unix(int64(*r.Exp), 0).UTC(),
	}, nil
}

func decodificar(parte string, destino any) error {
	datos, err := base64.RawURLEncoding.DecodeString(parte)
	if err != nil {
		return err
	}
	return json.Unmarshal(datos, destino)
}

// aud puede venir como texto o como lista.
func contieneAudiencia(aud json.RawMessage, esperada string) bool {
	var lista []string
	if json.Unmarshal(aud, &lista) == nil {
		return slices.Contains(lista, esperada)
	}
	var unica string
	return json.Unmarshal(aud, &unica) == nil && unica == esperada
}

func (v *Verificador) llave(ctx context.Context, kid string) (ed25519.PublicKey, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if llave, ok := v.llaves[kid]; ok {
		return llave, nil
	}
	if !v.ultimoIntent.IsZero() && v.ahora().Sub(v.ultimoIntent) < esperaEntreLecturas {
		if v.llaves == nil {
			return nil, ErrIdentidadNoDisponible
		}
		return nil, fmt.Errorf("%w: llave desconocida", ErrTokenInvalido)
	}
	v.ultimoIntent = v.ahora()
	llaves, err := v.leerJWKS(ctx)
	if err != nil {
		if v.llaves == nil {
			return nil, fmt.Errorf("%w: %v", ErrIdentidadNoDisponible, err)
		}
		return nil, fmt.Errorf("%w: llave desconocida", ErrTokenInvalido)
	}
	v.llaves = llaves
	if llave, ok := llaves[kid]; ok {
		return llave, nil
	}
	return nil, fmt.Errorf("%w: llave desconocida", ErrTokenInvalido)
}

type jwk struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	Kid string `json:"kid"`
	X   string `json:"x"`
}

func (v *Verificador) leerJWKS(ctx context.Context) (map[string]ed25519.PublicKey, error) {
	solicitud, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return nil, err
	}
	respuesta, err := v.cliente.Do(solicitud)
	if err != nil {
		return nil, err
	}
	defer respuesta.Body.Close()
	if respuesta.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("JWKS respondió HTTP %d", respuesta.StatusCode)
	}
	var conjunto struct {
		Keys []jwk `json:"keys"`
	}
	if err := json.NewDecoder(io.LimitReader(respuesta.Body, 1<<20)).Decode(&conjunto); err != nil {
		return nil, fmt.Errorf("JWKS inválido: %w", err)
	}
	llaves := make(map[string]ed25519.PublicKey)
	for _, k := range conjunto.Keys {
		if k.Kty != "OKP" || k.Crv != "Ed25519" || k.Kid == "" {
			continue
		}
		x, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil || len(x) != ed25519.PublicKeySize {
			continue
		}
		llaves[k.Kid] = ed25519.PublicKey(x)
	}
	if len(llaves) == 0 {
		return nil, errors.New("JWKS sin llaves Ed25519")
	}
	return llaves, nil
}
