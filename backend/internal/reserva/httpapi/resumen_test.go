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

type resumenEnMemoria struct {
	resumen  dominio.ResumenDeViajes
	err      error
	llamadas int
	usuario  string
}

func (r *resumenEnMemoria) Ver(_ context.Context, usuarioID string) (dominio.ResumenDeViajes, error) {
	r.llamadas++
	r.usuario = usuarioID
	return r.resumen, r.err
}

func pedirResumen(resumen *resumenEnMemoria, token string) *httptest.ResponseRecorder {
	ruteador := http.NewServeMux()
	httpapi.Registrar(ruteador, acceso.NuevaAutorizacion(verificadorDeEmbarque{}), httpapi.Servicios{Resumen: resumen}, 0, func() time.Time { return ahora })
	r := httptest.NewRequest(http.MethodGet, "/api/mis-viajes/resumen", nil)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	respuesta := httptest.NewRecorder()
	ruteador.ServeHTTP(respuesta, r)
	return respuesta
}

func TestResumenDeViajes(t *testing.T) {
	conViajes := dominio.ResumenDeViajes{
		Viajes:          3,
		TotalCentimos:   13500,
		RutaFrecuente:   dominio.RutaFrecuente{Origen: "Lima", Destino: "Trujillo", Veces: 2},
		AsientoMasUsado: 7,
	}
	pruebas := []struct {
		nombre   string
		token    string
		resumen  dominio.ResumenDeViajes
		err      error
		codigo   int
		quiere   map[string]any
		llamadas int
	}{
		{nombre: "responde el resumen de la cuenta", token: "pasajera", resumen: conViajes, codigo: 200, llamadas: 1,
			quiere: map[string]any{
				"viajes":          float64(3),
				"totalCentimos":   float64(13500),
				"rutaFrecuente":   map[string]any{"origen": "Lima", "destino": "Trujillo", "veces": float64(2)},
				"asientoMasUsado": float64(7),
			}},
		{nombre: "sin viajes la ruta y el asiento salen null", token: "pasajera", codigo: 200, llamadas: 1,
			quiere: map[string]any{"viajes": float64(0), "totalCentimos": float64(0), "rutaFrecuente": nil, "asientoMasUsado": nil}},
		{nombre: "cualquier rol con sesión puede verlo", token: "embarque", resumen: conViajes, codigo: 200, llamadas: 1,
			quiere: map[string]any{
				"viajes":          float64(3),
				"totalCentimos":   float64(13500),
				"rutaFrecuente":   map[string]any{"origen": "Lima", "destino": "Trujillo", "veces": float64(2)},
				"asientoMasUsado": float64(7),
			}},
		{nombre: "sin sesión no entra", codigo: 401},
		{nombre: "un error inesperado no cuenta detalles", token: "pasajera", err: errors.New("se cayo la base"), codigo: 500,
			quiere: map[string]any{"error": "Internal Server Error"}, llamadas: 1},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			resumen := &resumenEnMemoria{resumen: p.resumen, err: p.err}

			respuesta := pedirResumen(resumen, p.token)

			if respuesta.Code != p.codigo {
				t.Fatalf("GET mis-viajes/resumen = %d %s, quiere %d", respuesta.Code, respuesta.Body, p.codigo)
			}
			if resumen.llamadas != p.llamadas {
				t.Errorf("llamadas al servicio = %d, quiere %d", resumen.llamadas, p.llamadas)
			}
			if p.quiere != nil {
				if diff := cmp.Diff(any(p.quiere), cuerpoDe(t, respuesta)); diff != "" {
					t.Errorf("cuerpo (-quiere +obtiene):\n%s", diff)
				}
			}
		})
	}

	t.Run("la cuenta sale del token", func(t *testing.T) {
		resumen := &resumenEnMemoria{}

		pedirResumen(resumen, "pasajera")

		if resumen.usuario != "pasajera-1" {
			t.Errorf("Ver(%q), quiere pasajera-1", resumen.usuario)
		}
	})
}
