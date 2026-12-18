package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"servicio-iva/internal/auth"
	"servicio-iva/internal/registro"
)

// Verificador valida el token de sesión (lo implementa auth.Verificador).
type Verificador interface {
	Verificar(ctx context.Context, token string) (auth.Sesion, error)
}

type claveSesion struct{}

type claveToken struct{}

// tokenDe devuelve el JWT recibido, para reenviarlo a otros servicios.
func tokenDe(ctx context.Context) string {
	token, _ := ctx.Value(claveToken{}).(string)
	return token
}

// sesionDe devuelve la sesión que dejó el middleware de seguridad.
func sesionDe(ctx context.Context) auth.Sesion {
	sesion, _ := ctx.Value(claveSesion{}).(auth.Sesion)
	return sesion
}

// esquemasSeguridad describe en OpenAPI las dos formas de enviar la sesión.
var esquemasSeguridad = map[string]*huma.SecurityScheme{
	"sesion": {Type: "apiKey", In: "cookie", Name: "sesion",
		Description: "JWT EdDSA emitido por Identidad (Grupo 6) en la cookie HttpOnly sesion"},
	"bearer": {Type: "http", Scheme: "bearer", BearerFormat: "JWT",
		Description: "El mismo JWT, para llamadas entre servicios y pruebas"},
}

var requiereSesion = []map[string][]string{{"sesion": {}}, {"bearer": {}}}

// leerToken toma el JWT de la cookie sesion o, si no viene, de Authorization: Bearer.
func leerToken(ctx huma.Context) string {
	if cookie, err := huma.ReadCookie(ctx, "sesion"); err == nil && cookie.Value != "" {
		return cookie.Value
	}
	if valor, ok := strings.CutPrefix(ctx.Header("Authorization"), "Bearer "); ok {
		return strings.TrimSpace(valor)
	}
	return ""
}

// protegido exige una sesión válida con el permiso dado antes de leer la entrada:
//   - sin token o token inválido → 401
//   - token válido sin el permiso → 403
//   - no se puede consultar el JWKS de Identidad → 503
func protegido(a huma.API, v Verificador, permiso string) huma.Middlewares {
	return huma.Middlewares{func(ctx huma.Context, siguiente func(huma.Context)) {
		requestID := registro.RequestID(ctx.Context())
		token := leerToken(ctx)
		if token == "" {
			ctx.SetHeader("WWW-Authenticate", `Bearer realm="servicio-iva"`)
			_ = huma.WriteErr(a, ctx, http.StatusUnauthorized, "Falta la sesión: inicia sesión en Identidad")
			return
		}
		sesion, err := v.Verificar(ctx.Context(), token)
		if errors.Is(err, auth.ErrIdentidadNoDisponible) {
			slog.ErrorContext(ctx.Context(), "no se pudo leer el JWKS de Identidad", "request_id", requestID, "error", err)
			_ = huma.WriteErr(a, ctx, http.StatusServiceUnavailable, "No se pudo validar la sesión: Identidad no responde")
			return
		}
		if err != nil {
			slog.WarnContext(ctx.Context(), "sesión rechazada", "request_id", requestID, "motivo", err.Error())
			ctx.SetHeader("WWW-Authenticate", `Bearer realm="servicio-iva", error="invalid_token"`)
			_ = huma.WriteErr(a, ctx, http.StatusUnauthorized, "La sesión no es válida o expiró")
			return
		}
		if !sesion.Tiene(permiso) {
			slog.WarnContext(ctx.Context(), "acceso denegado", "request_id", requestID,
				"usuario", sesion.UsuarioID, "rol", sesion.Rol, "permiso", permiso)
			_ = huma.WriteErr(a, ctx, http.StatusForbidden, "No tienes el permiso "+permiso)
			return
		}
		siguiente(huma.WithValue(huma.WithValue(ctx, claveSesion{}, sesion), claveToken{}, token))
	}}
}

// actorDe arma el actor de auditoría con el usuario y el X-Request-Id.
func actorDe(ctx context.Context) actorAuditoria {
	return actorAuditoria{UsuarioID: sesionDe(ctx).UsuarioID, RequestID: registro.RequestID(ctx)}
}
