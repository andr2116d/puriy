package httpapi_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

type eleccionFalsa struct {
	detalle dominio.DetalleViaje
	err     error
	pedido  [3]int64
}

func (e *eleccionFalsa) Servicios(_ context.Context, salidaID int64, sube, baja int) (dominio.DetalleViaje, error) {
	e.pedido = [3]int64{salidaID, int64(sube), int64(baja)}
	return e.detalle, e.err
}

func pedirServicios(t *testing.T, eleccion *eleccionFalsa, ruta string) map[string]any {
	t.Helper()
	respuesta := pedirA(t, &buscadorFalso{}, eleccion, ruta)
	if respuesta.Code != http.StatusOK {
		t.Fatalf("GET %s = %d %s, quiere 200", ruta, respuesta.Code, respuesta.Body.String())
	}
	if obtenido := respuesta.Header().Get("Cache-Control"); obtenido != "no-store" {
		t.Errorf("Cache-Control = %q, quiere no-store: el precio que se elige es siempre el vigente", obtenido)
	}
	return cuerpo[map[string]any](t, respuesta)
}

func TestServiciosDeUnViaje(t *testing.T) {
	sube := time.Date(2026, 12, 11, 5, 0, 0, 0, dominio.ZonaLima())
	eleccion := &eleccionFalsa{detalle: dominio.DetalleViaje{
		SalidaID:    7,
		Sube:        dominio.Parada{Orden: 2, Ciudad: "Trujillo", Terminal: "Terminal Trujillo", Hora: sube},
		Baja:        dominio.Parada{Orden: 3, Ciudad: "Chiclayo", Terminal: "Terminal Chiclayo", Hora: sube.Add(4 * time.Hour)},
		Comodidades: []string{"wifi", "baño"},
		Servicios: []dominio.ServicioDelViaje{
			{TipoAsiento: "Cama 140°", Pisos: []int{2}, PrecioCentimos: 3400, AsientosLibres: 0},
			{TipoAsiento: "Cama 160°", Pisos: []int{1}, PrecioCentimos: 4500, AsientosLibres: 11},
		},
	}}

	obtenido := pedirServicios(t, eleccion, "/api/viajes/7/servicios?sube=2&baja=3")

	quiere := map[string]any{
		"salidaId":        7.0,
		"sube":            map[string]any{"orden": 2.0, "ciudad": "Trujillo", "terminal": "Terminal Trujillo", "hora": "2026-12-11T05:00:00-05:00"},
		"baja":            map[string]any{"orden": 3.0, "ciudad": "Chiclayo", "terminal": "Terminal Chiclayo", "hora": "2026-12-11T09:00:00-05:00"},
		"duracionMinutos": 240.0,
		"comodidades":     []any{"wifi", "baño"},
		"servicios": []any{
			map[string]any{"tipoAsiento": "Cama 140°", "pisos": []any{2.0}, "precioCentimos": 3400.0, "asientosLibres": 0.0, "agotado": true},
			map[string]any{"tipoAsiento": "Cama 160°", "pisos": []any{1.0}, "precioCentimos": 4500.0, "asientosLibres": 11.0, "agotado": false},
		},
	}
	if diff := cmp.Diff(quiere, obtenido); diff != "" {
		t.Errorf("GET /api/viajes/7/servicios (-quiere +obtenido):\n%s", diff)
	}
	if eleccion.pedido != [3]int64{7, 2, 3} {
		t.Errorf("pedido = %v, quiere la salida 7 de la parada 2 a la 3", eleccion.pedido)
	}
}

func TestServiciosSinComodidades(t *testing.T) {
	eleccion := &eleccionFalsa{detalle: dominio.DetalleViaje{
		SalidaID:  7,
		Servicios: []dominio.ServicioDelViaje{{TipoAsiento: "Semicama", Pisos: []int{1}, PrecioCentimos: 5400, AsientosLibres: 36}},
	}}

	obtenido := pedirServicios(t, eleccion, "/api/viajes/7/servicios?sube=1&baja=2")

	if diff := cmp.Diff([]any{}, obtenido["comodidades"]); diff != "" {
		t.Errorf("comodidades de un bus sin ninguna (-quiere +obtenido):\n%s", diff)
	}
}

func TestServiciosQueNoSePuedenElegir(t *testing.T) {
	pruebas := []struct {
		nombre  string
		ruta    string
		err     error
		estado  int
		mensaje string
	}{
		{nombre: "salida que no es un número", ruta: "/api/viajes/siete/servicios?sube=2&baja=3", estado: http.StatusNotFound, mensaje: "No encontramos ese viaje. Vuelve a buscar."},
		{nombre: "sin parada de subida", ruta: "/api/viajes/7/servicios?baja=3", estado: http.StatusNotFound, mensaje: "No encontramos ese viaje. Vuelve a buscar."},
		{nombre: "parada que no es un número", ruta: "/api/viajes/7/servicios?sube=2&baja=tres", estado: http.StatusNotFound, mensaje: "No encontramos ese viaje. Vuelve a buscar."},
		{nombre: "viaje que no existe", ruta: "/api/viajes/7/servicios?sube=2&baja=3", err: dominio.ErrViajeNoEncontrado, estado: http.StatusNotFound, mensaje: "No encontramos ese viaje. Vuelve a buscar."},
		{nombre: "viaje que ya no se vende", ruta: "/api/viajes/7/servicios?sube=2&baja=3", err: fmt.Errorf("salida 7: %w", dominio.ErrVentaCerrada), estado: http.StatusConflict, mensaje: "Este viaje ya no está a la venta. Elige otro horario."},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			respuesta := pedirA(t, &buscadorFalso{}, &eleccionFalsa{err: p.err}, p.ruta)

			if respuesta.Code != p.estado {
				t.Fatalf("GET %s = %d, quiere %d", p.ruta, respuesta.Code, p.estado)
			}
			if diff := cmp.Diff(map[string]string{"error": p.mensaje}, cuerpo[map[string]string](t, respuesta)); diff != "" {
				t.Errorf("GET %s (-quiere +obtenido):\n%s", p.ruta, diff)
			}
		})
	}
}

func TestServiciosConFalla(t *testing.T) {
	respuesta := pedirA(t, &buscadorFalso{}, &eleccionFalsa{err: errors.New("la base no responde")}, "/api/viajes/7/servicios?sube=2&baja=3")

	if respuesta.Code != http.StatusInternalServerError {
		t.Errorf("GET con la base caída = %d, quiere 500", respuesta.Code)
	}
}
