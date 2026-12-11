package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
	"github.com/andr2116d/puriy/backend/internal/busqueda/httpapi"
)

type buscadorFalso struct {
	resultado dominio.Resultado
	ciudades  []string
	err       error
	pedido    [3]string
}

func (b *buscadorFalso) Buscar(_ context.Context, origen, destino, fecha string) (dominio.Resultado, error) {
	b.pedido = [3]string{origen, destino, fecha}
	return b.resultado, b.err
}

func (b *buscadorFalso) Ciudades(context.Context) ([]string, error) {
	return b.ciudades, b.err
}

func pedir(t *testing.T, buscador *buscadorFalso, ruta string) *httptest.ResponseRecorder {
	t.Helper()
	return pedirA(t, buscador, &eleccionFalsa{}, ruta)
}

func pedirA(t *testing.T, buscador *buscadorFalso, eleccion *eleccionFalsa, ruta string) *httptest.ResponseRecorder {
	t.Helper()
	ruteador := http.NewServeMux()
	httpapi.Registrar(ruteador, httpapi.Servicios{Buscador: buscador, Eleccion: eleccion})
	respuesta := httptest.NewRecorder()
	ruteador.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, ruta, nil))
	return respuesta
}

func cuerpo[T any](t *testing.T, respuesta *httptest.ResponseRecorder) T {
	t.Helper()
	var valor T
	if err := json.NewDecoder(respuesta.Body).Decode(&valor); err != nil {
		t.Fatalf("leer la respuesta %q: %v", respuesta.Body.String(), err)
	}
	return valor
}

func TestBuscarViajes(t *testing.T) {
	lima := dominio.ZonaLima()
	sube := time.Date(2026, 12, 11, 5, 0, 0, 0, lima)
	buscador := &buscadorFalso{resultado: dominio.Resultado{Viajes: []dominio.Viaje{{
		SalidaID: 7,
		Sube:     dominio.Parada{Orden: 2, Ciudad: "Trujillo", Terminal: "Terminal Trujillo", Hora: sube},
		Baja:     dominio.Parada{Orden: 3, Ciudad: "Chiclayo", Terminal: "Terminal Chiclayo", Hora: sube.Add(4 * time.Hour)},
		Servicios: []dominio.Servicio{
			{TipoAsiento: "Cama 140°", PrecioCentimos: 3400},
			{TipoAsiento: "Cama 160°", PrecioCentimos: 4300},
		},
		AsientosLibres: 13,
	}}}}

	respuesta := pedir(t, buscador, "/api/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11")

	if respuesta.Code != http.StatusOK {
		t.Fatalf("estado = %d, quiere 200", respuesta.Code)
	}
	if diff := cmp.Diff([3]string{"Trujillo", "Chiclayo", "2026-12-11"}, buscador.pedido); diff != "" {
		t.Errorf("pedido al buscador (-quiere +obtenido):\n%s", diff)
	}
	viaje := map[string]any{
		"salidaId":            float64(7),
		"sube":                map[string]any{"orden": float64(2), "ciudad": "Trujillo", "terminal": "Terminal Trujillo", "hora": "2026-12-11T05:00:00-05:00"},
		"baja":                map[string]any{"orden": float64(3), "ciudad": "Chiclayo", "terminal": "Terminal Chiclayo", "hora": "2026-12-11T09:00:00-05:00"},
		"duracionMinutos":     float64(240),
		"precioDesdeCentimos": float64(3400),
		"servicios": []any{
			map[string]any{"tipoAsiento": "Cama 140°", "precioCentimos": float64(3400)},
			map[string]any{"tipoAsiento": "Cama 160°", "precioCentimos": float64(4300)},
		},
		"asientosLibres": float64(13),
	}
	quiere := map[string]any{"viajes": []any{viaje}, "conexiones": []any{}}
	if diff := cmp.Diff(quiere, cuerpo[map[string]any](t, respuesta)); diff != "" {
		t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
	}
}

func TestBuscarViajesSinResultados(t *testing.T) {
	respuesta := pedir(t, &buscadorFalso{}, "/api/viajes?origen=Lima&destino=Huaraz&fecha=2026-12-11")

	if obtenido := respuesta.Body.String(); respuesta.Code != http.StatusOK || obtenido != `{"viajes":[],"conexiones":[]}`+"\n" {
		t.Errorf("respuesta = %d %q, quiere 200 con las listas vacías", respuesta.Code, obtenido)
	}
}

func TestBuscarConexiones(t *testing.T) {
	lima := dominio.ZonaLima()
	tramo := func(id int64, origen, destino string, sube time.Time, horas int) dominio.Viaje {
		return dominio.Viaje{
			SalidaID:       id,
			Sube:           dominio.Parada{Orden: 1, Ciudad: origen, Terminal: "Terminal " + origen, Hora: sube},
			Baja:           dominio.Parada{Orden: 2, Ciudad: destino, Terminal: "Terminal " + destino, Hora: sube.Add(time.Duration(horas) * time.Hour)},
			Servicios:      []dominio.Servicio{{TipoAsiento: "Semicama", PrecioCentimos: 5000}},
			AsientosLibres: 20,
		}
	}
	primero := tramo(1, "Huaraz", "Lima", time.Date(2026, 12, 11, 8, 0, 0, 0, lima), 8)
	segundo := tramo(2, "Lima", "Ica", time.Date(2026, 12, 11, 17, 30, 0, 0, lima), 4)
	buscador := &buscadorFalso{resultado: dominio.Resultado{Conexiones: []dominio.Conexion{{Primero: primero, Segundo: segundo}}}}

	respuesta := pedir(t, buscador, "/api/viajes?origen=Huaraz&destino=Ica&fecha=2026-12-11")

	conexiones := cuerpo[struct {
		Conexiones []struct {
			Primero             struct{ SalidaID int64 }
			Segundo             struct{ SalidaID int64 }
			EsperaMinutos       int
			DuracionMinutos     int
			PrecioDesdeCentimos int64
		}
	}](t, respuesta).Conexiones
	if len(conexiones) != 1 {
		t.Fatalf("conexiones = %d, quiere 1", len(conexiones))
	}
	c := conexiones[0]
	if c.Primero.SalidaID != 1 || c.Segundo.SalidaID != 2 || c.EsperaMinutos != 90 || c.DuracionMinutos != 810 || c.PrecioDesdeCentimos != 10000 {
		t.Errorf("conexión = %+v, quiere 1 y 2 con 90 minutos de espera, 810 en total y 10000 céntimos", c)
	}
}

func TestBuscarViajesRechazado(t *testing.T) {
	pruebas := []struct {
		err     error
		mensaje string
	}{
		{err: dominio.ErrFechaPasada, mensaje: "Elige una fecha desde hoy."},
		{err: dominio.ErrMismaCiudad, mensaje: "El origen y el destino deben ser distintos."},
		{err: dominio.ErrFechaLejana, mensaje: "Elige una fecha dentro de los próximos 90 días."},
		{err: dominio.ErrFechaInvalida, mensaje: "La fecha no es válida."},
		{err: dominio.ErrFaltaCiudad, mensaje: "Elige el origen y el destino."},
		{err: dominio.ErrCiudadInvalida, mensaje: "No tenemos terminal en esa ciudad."},
	}
	for _, p := range pruebas {
		t.Run(p.mensaje, func(t *testing.T) {
			buscador := &buscadorFalso{err: fmt.Errorf("%w: con detalle interno", p.err)}

			respuesta := pedir(t, buscador, "/api/viajes?origen=Lima&destino=Lima&fecha=2026-12-08")

			if respuesta.Code != http.StatusBadRequest {
				t.Errorf("estado = %d, quiere 400", respuesta.Code)
			}
			if diff := cmp.Diff(map[string]string{"error": p.mensaje}, cuerpo[map[string]string](t, respuesta)); diff != "" {
				t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
			}
		})
	}
}

func TestBuscarViajesConFalla(t *testing.T) {
	respuesta := pedir(t, &buscadorFalso{err: errors.New("la base no responde en 10.0.3.4")}, "/api/viajes?origen=Lima&destino=Trujillo&fecha=2026-12-11")

	if respuesta.Code != http.StatusInternalServerError {
		t.Errorf("estado = %d, quiere 500", respuesta.Code)
	}
	if diff := cmp.Diff(map[string]string{"error": "Internal Server Error"}, cuerpo[map[string]string](t, respuesta)); diff != "" {
		t.Errorf("cuerpo sin el detalle interno (-quiere +obtenido):\n%s", diff)
	}
}

func TestCiudades(t *testing.T) {
	respuesta := pedir(t, &buscadorFalso{ciudades: []string{"Chiclayo", "Lima"}}, "/api/ciudades")

	if respuesta.Code != http.StatusOK {
		t.Fatalf("estado = %d, quiere 200", respuesta.Code)
	}
	if cache := respuesta.Header().Get("Cache-Control"); cache != "public, max-age=3600" {
		t.Errorf("Cache-Control = %q, quiere que CloudFront la guarde una hora", cache)
	}
	if diff := cmp.Diff([]string{"Chiclayo", "Lima"}, cuerpo[[]string](t, respuesta)); diff != "" {
		t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
	}
}

// Un entorno recién creado no tiene ciudades hasta que administración carga las rutas; si CloudFront
// guardara esa lista vacía, el buscador seguiría sin ciudades hasta una hora después de cargarlas.
func TestCiudadesSinNinguna(t *testing.T) {
	respuesta := pedir(t, &buscadorFalso{}, "/api/ciudades")

	if respuesta.Code != http.StatusOK || respuesta.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("respuesta = %d con Cache-Control %q, quiere 200 sin guardar en la caché", respuesta.Code, respuesta.Header().Get("Cache-Control"))
	}
	if obtenido := strings.TrimSpace(respuesta.Body.String()); obtenido != "[]" {
		t.Errorf("cuerpo = %s, quiere una lista vacía", obtenido)
	}
}

func TestCiudadesConFalla(t *testing.T) {
	respuesta := pedir(t, &buscadorFalso{err: errors.New("la base no responde")}, "/api/ciudades")

	if respuesta.Code != http.StatusInternalServerError || respuesta.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("respuesta = %d con Cache-Control %q, quiere 500 sin guardar en la caché", respuesta.Code, respuesta.Header().Get("Cache-Control"))
	}
}
