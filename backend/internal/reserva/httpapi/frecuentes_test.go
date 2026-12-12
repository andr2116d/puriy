package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	acceso "github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
)

type pasajerosEnMemoria struct {
	pasajeros []dominio.Pasajero
	err       error
	usuario   string
}

func (p *pasajerosEnMemoria) Listar(_ context.Context, usuarioID string) ([]dominio.Pasajero, error) {
	p.usuario = usuarioID
	return p.pasajeros, p.err
}

func TestMisPasajeros(t *testing.T) {
	ana := dominio.Pasajero{TipoDocumento: "DNI", NumeroDocumento: "45678912", Nombres: "Ana", Apellidos: "Torres", Nacimiento: time.Date(1990, 3, 2, 0, 0, 0, 0, time.UTC)}
	pruebas := []struct {
		nombre    string
		token     string
		pasajeros []dominio.Pasajero
		err       error
		codigo    int
		quiere    map[string]any
		usuario   string
	}{
		{nombre: "lista los de la cuenta del token", token: "pasajera", pasajeros: []dominio.Pasajero{ana}, codigo: 200, usuario: "pasajera-1",
			quiere: map[string]any{"pasajeros": []any{map[string]any{
				"tipoDocumento": "DNI", "numeroDocumento": "45678912", "nombres": "Ana", "apellidos": "Torres", "fechaNacimiento": "1990-03-02"}}}},
		{nombre: "sin ninguno responde una lista vacía y no null", token: "pasajera", codigo: 200, usuario: "pasajera-1",
			quiere: map[string]any{"pasajeros": []any{}}},
		{nombre: "sin sesión no entra", codigo: 401},
		{nombre: "un error inesperado no cuenta detalles", token: "pasajera", err: errors.New("45678912"), codigo: 500, usuario: "pasajera-1",
			quiere: map[string]any{"error": "Internal Server Error"}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			pasajeros := &pasajerosEnMemoria{pasajeros: p.pasajeros, err: p.err}
			ruteador := http.NewServeMux()
			httpapi.Registrar(ruteador, acceso.NuevaAutorizacion(verificadorDeEmbarque{}), httpapi.Servicios{Pasajeros: pasajeros}, 0, func() time.Time { return ahora })
			pedido := httptest.NewRequest(http.MethodGet, "/api/mis-pasajeros", nil)
			if p.token != "" {
				pedido.Header.Set("Authorization", "Bearer "+p.token)
			}
			respuesta := httptest.NewRecorder()

			ruteador.ServeHTTP(respuesta, pedido)

			if respuesta.Code != p.codigo || pasajeros.usuario != p.usuario {
				t.Fatalf("GET mis-pasajeros = %d de %q, quiere %d de %q", respuesta.Code, pasajeros.usuario, p.codigo, p.usuario)
			}
			if p.quiere == nil {
				return
			}
			if diff := cmp.Diff(p.quiere, cuerpoDe(t, respuesta)); diff != "" {
				t.Errorf("cuerpo (-quiere +obtiene):\n%s", diff)
			}
			if guardar := respuesta.Header().Get("Cache-Control"); guardar != "no-store" {
				t.Errorf("Cache-Control = %q, quiere no-store: son datos personales", guardar)
			}
		})
	}
}
