package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/dominio"
	"github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
)

type verificadorEnMemoria struct {
	identidades map[string]dominio.Identidad
	err         error
}

func (v verificadorEnMemoria) Verificar(_ context.Context, token string) (dominio.Identidad, error) {
	if v.err != nil {
		return dominio.Identidad{}, v.err
	}
	identidad, ok := v.identidades[token]
	if !ok {
		return dominio.Identidad{}, dominio.ErrSinSesion
	}
	return identidad, nil
}

func nuevaAutorizacion() *aplicacion.Autorizacion {
	return aplicacion.NuevaAutorizacion(verificadorEnMemoria{identidades: map[string]dominio.Identidad{
		"token-pasajera":   {UsuarioID: "pasajera-1", Rol: dominio.Pasajero},
		"token-vendedora":  {UsuarioID: "vendedora-1", Rol: dominio.AgenteVentas},
		"token-sin-grupo":  {UsuarioID: "personal-1"},
		"token-supervisor": {UsuarioID: "supervisor-1", Rol: dominio.Supervisor},
	}})
}

func ventaEnTerminal(autorizacion *aplicacion.Autorizacion) http.Handler {
	return httpapi.Exigir(autorizacion, dominio.AgenteVentas)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		identidad, _ := httpapi.IdentidadDe(r.Context())
		w.Header().Set("X-Usuario", identidad.UsuarioID)
		w.WriteHeader(http.StatusOK)
	}))
}

func pedido(cabecera, cuerpo string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/venta-terminal", strings.NewReader(cuerpo))
	if cabecera != "" {
		r.Header.Set("Authorization", cabecera)
	}
	return r
}

func TestExigir(t *testing.T) {
	pruebas := []struct {
		nombre        string
		cabecera      string
		cuerpo        string
		rolInventado  string
		quiere        int
		quiereUsuario string
	}{
		{nombre: "agente de ventas entra", cabecera: "Bearer token-vendedora", quiere: http.StatusOK, quiereUsuario: "vendedora-1"},
		{nombre: "pasajera en la venta en terminal", cabecera: "Bearer token-pasajera", quiere: http.StatusForbidden},
		{nombre: "rol inventado en el pedido", cabecera: "Bearer token-pasajera", cuerpo: `{"rol":"supervisor"}`, rolInventado: "supervisor", quiere: http.StatusForbidden},
		{nombre: "personal sin grupo", cabecera: "Bearer token-sin-grupo", quiere: http.StatusForbidden},
		{nombre: "otro rol del personal", cabecera: "Bearer token-supervisor", quiere: http.StatusForbidden},
		{nombre: "sin token", quiere: http.StatusUnauthorized},
		{nombre: "token falso", cabecera: "Bearer token-falso", quiere: http.StatusUnauthorized},
		{nombre: "esquema distinto de Bearer", cabecera: "Basic token-vendedora", quiere: http.StatusUnauthorized},
		{nombre: "Bearer sin token", cabecera: "Bearer ", quiere: http.StatusUnauthorized},
		{nombre: "Bearer en minúscula", cabecera: "bearer token-vendedora", quiere: http.StatusOK, quiereUsuario: "vendedora-1"},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			r := pedido(p.cabecera, p.cuerpo)
			if p.rolInventado != "" {
				r.Header.Set("X-Rol", p.rolInventado)
			}
			respuesta := httptest.NewRecorder()

			ventaEnTerminal(nuevaAutorizacion()).ServeHTTP(respuesta, r)

			if respuesta.Code != p.quiere {
				t.Errorf("POST /api/venta-terminal con %q = %d, quiere %d", p.cabecera, respuesta.Code, p.quiere)
			}
			if usuario := respuesta.Header().Get("X-Usuario"); usuario != p.quiereUsuario {
				t.Errorf("usuario que llega al handler = %q, quiere %q", usuario, p.quiereUsuario)
			}
		})
	}
}

func TestExigirPideToken(t *testing.T) {
	respuesta := httptest.NewRecorder()

	ventaEnTerminal(nuevaAutorizacion()).ServeHTTP(respuesta, pedido("", ""))

	if obtenido := respuesta.Header().Get("WWW-Authenticate"); obtenido != "Bearer" {
		t.Errorf("WWW-Authenticate = %q, quiere %q", obtenido, "Bearer")
	}
}

func TestExigirSinLlaves(t *testing.T) {
	autorizacion := aplicacion.NuevaAutorizacion(verificadorEnMemoria{err: errors.New("Cognito no responde")})
	respuesta := httptest.NewRecorder()

	ventaEnTerminal(autorizacion).ServeHTTP(respuesta, pedido("Bearer token-vendedora", ""))

	if respuesta.Code != http.StatusServiceUnavailable {
		t.Errorf("POST /api/venta-terminal sin llaves = %d, quiere %d", respuesta.Code, http.StatusServiceUnavailable)
	}
	if strings.Contains(respuesta.Body.String(), "Cognito") {
		t.Errorf("la respuesta muestra el detalle interno: %q", respuesta.Body.String())
	}
}

func TestSesion(t *testing.T) {
	ruteador := http.NewServeMux()
	httpapi.Registrar(ruteador, nuevaAutorizacion())

	t.Run("devuelve el rol que dice el token", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/api/sesion", nil)
		r.Header.Set("Authorization", "Bearer token-supervisor")
		respuesta := httptest.NewRecorder()

		ruteador.ServeHTTP(respuesta, r)

		if respuesta.Code != http.StatusOK {
			t.Fatalf("GET /api/sesion = %d, quiere %d", respuesta.Code, http.StatusOK)
		}
		if tipo := respuesta.Header().Get("Content-Type"); tipo != "application/json" {
			t.Errorf("Content-Type = %q, quiere application/json", tipo)
		}
		var obtenido map[string]string
		if err := json.NewDecoder(respuesta.Body).Decode(&obtenido); err != nil {
			t.Fatalf("leer respuesta: %v", err)
		}
		quiere := map[string]string{"usuarioId": "supervisor-1", "rol": "supervisor"}
		if diff := cmp.Diff(quiere, obtenido); diff != "" {
			t.Errorf("GET /api/sesion (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("sin sesión", func(t *testing.T) {
		respuesta := httptest.NewRecorder()

		ruteador.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, "/api/sesion", nil))

		if respuesta.Code != http.StatusUnauthorized {
			t.Errorf("GET /api/sesion sin token = %d, quiere %d", respuesta.Code, http.StatusUnauthorized)
		}
	})

	t.Run("personal sin grupo", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/api/sesion", nil)
		r.Header.Set("Authorization", "Bearer token-sin-grupo")
		respuesta := httptest.NewRecorder()

		ruteador.ServeHTTP(respuesta, r)

		if respuesta.Code != http.StatusForbidden {
			t.Errorf("GET /api/sesion sin grupo = %d, quiere %d", respuesta.Code, http.StatusForbidden)
		}
	})
}

func TestPaneles(t *testing.T) {
	pruebas := []struct {
		nombre      string
		token       string
		ruta        string
		quiere      int
		quierePanel string
	}{
		{nombre: "pasajera en mis viajes", token: "token-pasajera", ruta: "/api/paneles/mis-viajes", quiere: http.StatusOK, quierePanel: "Mis viajes"},
		{nombre: "agente de ventas en la venta en terminal", token: "token-vendedora", ruta: "/api/paneles/venta-terminal", quiere: http.StatusOK, quierePanel: "Venta en terminal"},
		{nombre: "supervisor en el resumen", token: "token-supervisor", ruta: "/api/paneles/resumen", quiere: http.StatusOK, quierePanel: "Resumen"},
		{nombre: "pasajera en la venta en terminal", token: "token-pasajera", ruta: "/api/paneles/venta-terminal", quiere: http.StatusForbidden},
		{nombre: "pasajera en el embarque", token: "token-pasajera", ruta: "/api/paneles/embarque", quiere: http.StatusForbidden},
		{nombre: "pasajera en el resumen", token: "token-pasajera", ruta: "/api/paneles/resumen", quiere: http.StatusForbidden},
		{nombre: "agente de ventas en el resumen", token: "token-vendedora", ruta: "/api/paneles/resumen", quiere: http.StatusForbidden},
		{nombre: "personal en mis viajes", token: "token-supervisor", ruta: "/api/paneles/mis-viajes", quiere: http.StatusForbidden},
		{nombre: "sin token", ruta: "/api/paneles/mis-viajes", quiere: http.StatusUnauthorized},
	}
	ruteador := http.NewServeMux()
	httpapi.Registrar(ruteador, nuevaAutorizacion())
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, p.ruta, nil)
			if p.token != "" {
				r.Header.Set("Authorization", "Bearer "+p.token)
			}
			respuesta := httptest.NewRecorder()

			ruteador.ServeHTTP(respuesta, r)

			if respuesta.Code != p.quiere {
				t.Fatalf("GET %s con %q = %d, quiere %d", p.ruta, p.token, respuesta.Code, p.quiere)
			}
			if p.quiere != http.StatusOK {
				return
			}
			var obtenido map[string]string
			if err := json.NewDecoder(respuesta.Body).Decode(&obtenido); err != nil {
				t.Fatalf("leer respuesta: %v", err)
			}
			if diff := cmp.Diff(map[string]string{"panel": p.quierePanel}, obtenido); diff != "" {
				t.Errorf("GET %s (-quiere +obtenido):\n%s", p.ruta, diff)
			}
		})
	}
}

func TestAdmitir(t *testing.T) {
	manejador := httpapi.Admitir(nuevaAutorizacion())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		identidad, _ := httpapi.IdentidadDe(r.Context())
		w.Header().Set("X-Usuario", identidad.UsuarioID)
	}))
	pruebas := []struct {
		nombre   string
		cabecera string
		estado   int
		usuario  string
	}{
		{nombre: "sin cuenta pasa sin identidad", estado: http.StatusOK},
		{nombre: "con sesión lleva su identidad", cabecera: "Bearer token-pasajera", estado: http.StatusOK, usuario: "pasajera-1"},
		{nombre: "un token que no sirve no pasa como invitado", cabecera: "Bearer token-vencido", estado: http.StatusUnauthorized},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			respuesta := httptest.NewRecorder()

			manejador.ServeHTTP(respuesta, pedido(p.cabecera, ""))

			if respuesta.Code != p.estado || respuesta.Header().Get("X-Usuario") != p.usuario {
				t.Errorf("Admitir(%q) = (%d, %q), quiere (%d, %q)", p.cabecera, respuesta.Code, respuesta.Header().Get("X-Usuario"), p.estado, p.usuario)
			}
		})
	}
}
