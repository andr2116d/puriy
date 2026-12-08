package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/dominio"
)

type llaveIdentidad struct{}

// Exigir deja pasar solo los pedidos con un token válido cuyo rol está entre los permitidos. El rol
// sale siempre del token verificado: nada de lo que mande el navegador lo cambia.
func Exigir(autorizacion *aplicacion.Autorizacion, permitidos ...dominio.Rol) func(http.Handler) http.Handler {
	return func(siguiente http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			identidad, err := autorizacion.Autorizar(r.Context(), tokenDe(r), permitidos...)
			switch {
			case errors.Is(err, dominio.ErrSinSesion):
				w.Header().Set("WWW-Authenticate", "Bearer")
				http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
				return
			case errors.Is(err, dominio.ErrSinPermiso):
				http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
				return
			case err != nil:
				slog.ErrorContext(r.Context(), "falló la verificación de la sesión", "error", err)
				http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
				return
			}
			siguiente.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), llaveIdentidad{}, identidad)))
		})
	}
}

// IdentidadDe devuelve la identidad que Exigir dejó en el contexto.
func IdentidadDe(ctx context.Context) (dominio.Identidad, bool) {
	identidad, ok := ctx.Value(llaveIdentidad{}).(dominio.Identidad)
	return identidad, ok
}

func tokenDe(r *http.Request) string {
	esquema, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(esquema, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

// Registrar agrega las rutas de acceso al ruteador.
func Registrar(ruteador *http.ServeMux, autorizacion *aplicacion.Autorizacion) {
	ruteador.Handle("GET /api/sesion", Exigir(autorizacion, dominio.TodosLosRoles()...)(http.HandlerFunc(sesion)))
	registrarPaneles(ruteador, autorizacion)
}

func sesion(w http.ResponseWriter, r *http.Request) {
	identidad, _ := IdentidadDe(r.Context())
	responderJSON(w, r, struct {
		UsuarioID string `json:"usuarioId"`
		Rol       string `json:"rol"`
	}{UsuarioID: identidad.UsuarioID, Rol: identidad.Rol.String()})
}

func responderJSON(w http.ResponseWriter, r *http.Request, cuerpo any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		slog.ErrorContext(r.Context(), "falló la respuesta", "ruta", r.URL.Path, "error", err)
	}
}
