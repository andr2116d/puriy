package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/dominio"
	"github.com/andr2116d/puriy/backend/internal/basedatos"
	busquedadominio "github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
	busquedahttp "github.com/andr2116d/puriy/backend/internal/busqueda/httpapi"
	programacionhttp "github.com/andr2116d/puriy/backend/internal/programacion/httpapi"
	reservahttp "github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
)

type buscadorVacio struct{}

func (buscadorVacio) Buscar(context.Context, string, string, string) (busquedadominio.Resultado, error) {
	return busquedadominio.Resultado{}, nil
}

func (buscadorVacio) Ciudades(context.Context) ([]string, error) {
	return nil, nil
}

// Servicios responde como si el viaje pedido no existiera.
func (buscadorVacio) Servicios(context.Context, int64, int, int) (busquedadominio.DetalleViaje, error) {
	return busquedadominio.DetalleViaje{}, busquedadominio.ErrViajeNoEncontrado
}

// Ficha responde como si el viaje pedido no existiera.
func (buscadorVacio) Ficha(context.Context, int64, int, int) (busquedadominio.FichaDelViaje, error) {
	return busquedadominio.FichaDelViaje{}, busquedadominio.ErrViajeNoEncontrado
}

type verificadorQueRechaza struct{}

func (verificadorQueRechaza) Verificar(context.Context, string) (dominio.Identidad, error) {
	return dominio.Identidad{}, dominio.ErrSinSesion
}

func TestRuteador(t *testing.T) {
	pruebas := []struct {
		nombre string
		metodo string
		ruta   string
		quiere int
	}{
		{nombre: "salud responde", metodo: http.MethodGet, ruta: "/api/salud", quiere: http.StatusOK},
		{nombre: "salud con método no permitido", metodo: http.MethodPost, ruta: "/api/salud", quiere: http.StatusMethodNotAllowed},
		{nombre: "ruta inexistente", metodo: http.MethodGet, ruta: "/api/no-existe", quiere: http.StatusNotFound},
		{nombre: "salud sin el prefijo api", metodo: http.MethodGet, ruta: "/salud", quiere: http.StatusNotFound},
		{nombre: "sesión sin token", metodo: http.MethodGet, ruta: "/api/sesion", quiere: http.StatusUnauthorized},
		{nombre: "administración de salidas sin token", metodo: http.MethodGet, ruta: "/api/admin/salidas", quiere: http.StatusUnauthorized},
		{nombre: "búsqueda de viajes sin token", metodo: http.MethodGet, ruta: "/api/viajes?origen=Lima&destino=Trujillo&fecha=2026-12-11", quiere: http.StatusOK},
		{nombre: "ciudades sin token", metodo: http.MethodGet, ruta: "/api/ciudades", quiere: http.StatusOK},
		{nombre: "una compra sin identificarse", metodo: http.MethodGet, ruta: "/api/compras/c-1", quiere: http.StatusBadRequest},
		{nombre: "servicios de un viaje sin token", metodo: http.MethodGet, ruta: "/api/viajes/7/servicios?sube=1&baja=2", quiere: http.StatusNotFound},
		{nombre: "ficha de un viaje sin token", metodo: http.MethodGet, ruta: "/api/viajes/7/ficha?sube=1&baja=2", quiere: http.StatusNotFound},
		{nombre: "anular una venta sin token", metodo: http.MethodPost, ruta: "/api/ventas/v-1/anulacion", quiere: http.StatusUnauthorized},
		{nombre: "cobrar en la terminal sin token", metodo: http.MethodPost, ruta: "/api/compras/c-1/venta", quiere: http.StatusUnauthorized},
		{nombre: "mandar un enlace de pago sin token", metodo: http.MethodPost, ruta: "/api/compras/c-1/enlace", quiere: http.StatusUnauthorized},
		{nombre: "la caja sin token", metodo: http.MethodGet, ruta: "/api/caja", quiere: http.StatusUnauthorized},
		{nombre: "cerrar la caja sin token", metodo: http.MethodPost, ruta: "/api/caja/cierre", quiere: http.StatusUnauthorized},
		{nombre: "crear una cuenta no pide sesión", metodo: http.MethodPost, ruta: "/api/cuentas", quiere: http.StatusBadRequest},
		{nombre: "confirmar el correo no pide sesión", metodo: http.MethodPost, ruta: "/api/cuentas/confirmacion", quiere: http.StatusBadRequest},
		{nombre: "el estado de la base no pide sesión", metodo: http.MethodGet, ruta: "/api/salud/base", quiere: http.StatusOK},
	}
	autorizacion := aplicacion.NuevaAutorizacion(verificadorQueRechaza{})
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			respuesta := httptest.NewRecorder()

			nuevoRuteador(autorizacion, programacionhttp.Servicios{}, busquedahttp.Servicios{Buscador: buscadorVacio{}, Eleccion: buscadorVacio{}, Ficha: buscadorVacio{}}, reservahttp.Servicios{}, nil, servicioDeCaja{}, 0, baseQueResponde).ServeHTTP(respuesta, httptest.NewRequest(p.metodo, p.ruta, nil))

			if respuesta.Code != p.quiere {
				t.Errorf("%s %s = %d, quiere %d", p.metodo, p.ruta, respuesta.Code, p.quiere)
			}
		})
	}
}

func baseQueResponde(context.Context) (basedatos.Revision, error) {
	return basedatos.Revision{TLS: true}, nil
}
