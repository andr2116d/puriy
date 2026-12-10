package httpapi_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
	"github.com/andr2116d/puriy/backend/internal/busqueda/httpapi"
)

type fichaFalsa struct {
	ficha  dominio.FichaDelViaje
	err    error
	pedido [3]int64
}

func (f *fichaFalsa) Ficha(_ context.Context, salidaID int64, sube, baja int) (dominio.FichaDelViaje, error) {
	f.pedido = [3]int64{salidaID, int64(sube), int64(baja)}
	return f.ficha, f.err
}

func pedirFicha(t *testing.T, ficha *fichaFalsa, ruta string) *httptest.ResponseRecorder {
	t.Helper()
	ruteador := http.NewServeMux()
	httpapi.Registrar(ruteador, httpapi.Servicios{Buscador: &buscadorFalso{}, Eleccion: &eleccionFalsa{}, Ficha: ficha})
	respuesta := httptest.NewRecorder()
	ruteador.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, ruta, nil))
	return respuesta
}

func TestFichaDeUnViaje(t *testing.T) {
	sube := time.Date(2026, 12, 11, 5, 0, 0, 0, dominio.ZonaLima())
	ficha := &fichaFalsa{ficha: dominio.FichaDelViaje{
		SalidaID: 7,
		Recorrido: []dominio.ParadaDelRecorrido{
			{Parada: dominio.Parada{Orden: 1, Ciudad: "Lima", Terminal: "Terminal Lima", Hora: sube.Add(-9 * time.Hour)}},
			{Parada: dominio.Parada{Orden: 2, Ciudad: "Trujillo", Terminal: "Terminal Trujillo", Hora: sube}, Sube: true},
			{Parada: dominio.Parada{Orden: 3, Ciudad: "Chiclayo", Terminal: "Terminal Chiclayo", Hora: sube.Add(4 * time.Hour)}, Baja: true},
		},
		Embarque:    dominio.TerminalDeEmbarque{Nombre: "Terminal Trujillo", Ciudad: "Trujillo", Direccion: "Av. España 2650", Referencia: "Cerca del óvalo"},
		Presentarse: sube.Add(-30 * time.Minute),
		Pisos:       []dominio.PisoDelBus{{Numero: 1, TipoAsiento: "Cama 160°", Asientos: 12}},
		Fotos: []dominio.FotoDelBus{{Versiones: []dominio.VersionDeFoto{
			{Ancho: 400, Clave: "fotos/400/a.jpg", URL: "https://d1.cloudfront.net/fotos/400/a.jpg"},
			{Ancho: 800, Clave: "fotos/800/a.jpg", URL: "https://d1.cloudfront.net/fotos/800/a.jpg"},
		}}},
	}}

	respuesta := pedirFicha(t, ficha, "/api/viajes/7/ficha?sube=2&baja=3")

	if respuesta.Code != http.StatusOK {
		t.Fatalf("GET ficha = %d %s, quiere 200", respuesta.Code, respuesta.Body.String())
	}
	if ficha.pedido != [3]int64{7, 2, 3} {
		t.Errorf("pidió %v, quiere la salida 7 de la parada 2 a la 3", ficha.pedido)
	}
	if obtenido := respuesta.Header().Get("Cache-Control"); obtenido != "public, max-age=60" {
		t.Errorf("Cache-Control = %q, quiere public, max-age=60", obtenido)
	}
	quiere := map[string]any{
		"salidaId": float64(7),
		"recorrido": []any{
			map[string]any{"orden": float64(1), "ciudad": "Lima", "terminal": "Terminal Lima", "hora": "2026-12-10T20:00:00-05:00", "sube": false, "baja": false},
			map[string]any{"orden": float64(2), "ciudad": "Trujillo", "terminal": "Terminal Trujillo", "hora": "2026-12-11T05:00:00-05:00", "sube": true, "baja": false},
			map[string]any{"orden": float64(3), "ciudad": "Chiclayo", "terminal": "Terminal Chiclayo", "hora": "2026-12-11T09:00:00-05:00", "sube": false, "baja": true},
		},
		"embarque":    map[string]any{"nombre": "Terminal Trujillo", "ciudad": "Trujillo", "direccion": "Av. España 2650", "referencia": "Cerca del óvalo"},
		"presentarse": "2026-12-11T04:30:00-05:00",
		"pisos":       []any{map[string]any{"numero": float64(1), "tipoAsiento": "Cama 160°", "asientos": float64(12)}},
		"fotos": []any{map[string]any{"versiones": []any{
			map[string]any{"ancho": float64(400), "url": "https://d1.cloudfront.net/fotos/400/a.jpg"},
			map[string]any{"ancho": float64(800), "url": "https://d1.cloudfront.net/fotos/800/a.jpg"},
		}}},
	}
	if diff := cmp.Diff(quiere, cuerpo[map[string]any](t, respuesta)); diff != "" {
		t.Errorf("respuesta (-quiere +tiene):\n%s", diff)
	}
}

func TestFichaSinFotosNiPisos(t *testing.T) {
	respuesta := pedirFicha(t, &fichaFalsa{}, "/api/viajes/7/ficha?sube=2&baja=3")

	datos := cuerpo[map[string]any](t, respuesta)
	if fmt.Sprint(datos["fotos"]) != "[]" || fmt.Sprint(datos["pisos"]) != "[]" || fmt.Sprint(datos["recorrido"]) != "[]" {
		t.Errorf("respuesta = %v, quiere listas vacías y no null", datos)
	}
}

func TestFichaQueNoExiste(t *testing.T) {
	pruebas := []struct {
		nombre string
		ruta   string
		err    error
	}{
		{nombre: "la salida no existe", ruta: "/api/viajes/7/ficha?sube=2&baja=3", err: fmt.Errorf("leer: %w", dominio.ErrViajeNoEncontrado)},
		{nombre: "la salida no es un número", ruta: "/api/viajes/siete/ficha?sube=2&baja=3"},
		{nombre: "falta dónde baja", ruta: "/api/viajes/7/ficha?sube=2"},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			respuesta := pedirFicha(t, &fichaFalsa{err: p.err}, p.ruta)
			if respuesta.Code != http.StatusNotFound {
				t.Errorf("GET %s = %d, quiere 404", p.ruta, respuesta.Code)
			}
		})
	}

	t.Run("un error de la base no da detalles", func(t *testing.T) {
		respuesta := pedirFicha(t, &fichaFalsa{err: errors.New("se cayó la base")}, "/api/viajes/7/ficha?sube=2&baja=3")
		if respuesta.Code != http.StatusInternalServerError {
			t.Errorf("código = %d, quiere 500", respuesta.Code)
		}
	})
}
