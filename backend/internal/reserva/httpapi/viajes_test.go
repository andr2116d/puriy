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

type viajesEnMemoria struct {
	pagina   dominio.PaginaDeViajes
	err      error
	llamadas int
	usuario  string
	cuales   dominio.CualesViajes
	numero   int
	unViaje  dominio.Viaje
	codigo   string
}

func (v *viajesEnMemoria) Listar(_ context.Context, usuarioID string, cuales dominio.CualesViajes, pagina int) (dominio.PaginaDeViajes, error) {
	v.llamadas++
	v.usuario, v.cuales, v.numero = usuarioID, cuales, pagina
	return v.pagina, v.err
}

func (v *viajesEnMemoria) Ver(_ context.Context, usuarioID, codigo string) (dominio.Viaje, error) {
	v.llamadas++
	v.usuario, v.codigo = usuarioID, codigo
	return v.unViaje, v.err
}

func pedirMisViajes(viajes *viajesEnMemoria, token, consulta string) *httptest.ResponseRecorder {
	ruteador := http.NewServeMux()
	httpapi.Registrar(ruteador, acceso.NuevaAutorizacion(verificadorDeEmbarque{}), httpapi.Servicios{Viajes: viajes}, 0, func() time.Time { return ahora })
	r := httptest.NewRequest(http.MethodGet, "/api/mis-viajes"+consulta, nil)
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	respuesta := httptest.NewRecorder()
	ruteador.ServeHTTP(respuesta, r)
	return respuesta
}

func TestMisViajes(t *testing.T) {
	salida := time.Date(2027, 1, 12, 20, 0, 0, 0, time.UTC)
	unViaje := dominio.PaginaDeViajes{
		Viajes: []dominio.Viaje{{Codigo: "venta-1", Origen: "Lima", Destino: "Trujillo", SaleEn: salida,
			Terminal: "Terminal Plaza Norte", Asientos: []dominio.AsientoDeViaje{{Numero: 2, Piso: 1, Tipo: "Cama 160°"}, {Numero: 3, Piso: 2, Tipo: "Semicama"}}, TotalCentimos: 9000, Estado: dominio.ViajePagado,
			Documentos: dominio.Documentos{BoletosListos: []int{2}, ComprobanteListo: true}}},
		HayMas: true,
	}
	quiereUnViaje := map[string]any{
		"viajes": []any{map[string]any{"codigo": "venta-1", "origen": "Lima", "destino": "Trujillo",
			"saleEn": "2027-01-12T20:00:00Z", "terminal": "Terminal Plaza Norte", "asientos": []any{
				map[string]any{"numero": float64(2), "piso": float64(1), "tipo": "Cama 160°"},
				map[string]any{"numero": float64(3), "piso": float64(2), "tipo": "Semicama"}},
			"totalCentimos": float64(9000), "estado": "pagado",
			"documentos": map[string]any{"boletosListos": []any{float64(2)}, "comprobanteListo": true}}},
		"hayMas": true,
	}
	pruebas := []struct {
		nombre   string
		token    string
		consulta string
		pagina   dominio.PaginaDeViajes
		err      error
		codigo   int
		quiere   map[string]any
		llamadas int
	}{
		{nombre: "lista los viajes de la cuenta", token: "pasajera", consulta: "?tipo=anteriores&pagina=2", pagina: unViaje,
			codigo: 200, quiere: quiereUnViaje, llamadas: 1},
		{nombre: "sin tipo ni página pide los próximos, página 1", token: "pasajera", pagina: unViaje,
			codigo: 200, quiere: quiereUnViaje, llamadas: 1},
		{nombre: "sin viajes responde una lista vacía y no null", token: "pasajera",
			codigo: 200, quiere: map[string]any{"viajes": []any{}, "hayMas": false}, llamadas: 1},
		{nombre: "cualquier rol con sesión puede verlos", token: "embarque", pagina: unViaje,
			codigo: 200, quiere: quiereUnViaje, llamadas: 1},
		{nombre: "sin sesión no entra", codigo: 401},
		{nombre: "una página que no es un número se rechaza", token: "pasajera", consulta: "?pagina=abc", codigo: 400,
			quiere: map[string]any{"error": "El pedido no es válido."}},
		{nombre: "una página que no existe responde 400", token: "pasajera", consulta: "?pagina=0", err: dominio.ErrConsultaInvalida, codigo: 400,
			quiere: map[string]any{"error": "Esa lista de viajes no existe.", "codigo": "consulta-invalida"}, llamadas: 1},
		{nombre: "un error inesperado no cuenta detalles", token: "pasajera", err: errors.New("se cayó la base"), codigo: 500,
			quiere: map[string]any{"error": "Internal Server Error"}, llamadas: 1},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			viajes := &viajesEnMemoria{pagina: p.pagina, err: p.err}

			respuesta := pedirMisViajes(viajes, p.token, p.consulta)

			if respuesta.Code != p.codigo {
				t.Fatalf("GET mis-viajes = %d %s, quiere %d", respuesta.Code, respuesta.Body, p.codigo)
			}
			if viajes.llamadas != p.llamadas {
				t.Errorf("llamadas al servicio = %d, quiere %d", viajes.llamadas, p.llamadas)
			}
			if p.quiere != nil {
				if diff := cmp.Diff(p.quiere, cuerpoDe(t, respuesta)); diff != "" {
					t.Errorf("cuerpo (-quiere +obtiene):\n%s", diff)
				}
			}
		})
	}

	t.Run("la cuenta sale del token y el tipo y la página, de la dirección", func(t *testing.T) {
		viajes := &viajesEnMemoria{}

		pedirMisViajes(viajes, "pasajera", "?tipo=anteriores&pagina=3")

		if viajes.usuario != "pasajera-1" || viajes.cuales != dominio.ViajesAnteriores || viajes.numero != 3 {
			t.Errorf("Listar(%q, %q, %d), quiere pasajera-1, anteriores y 3", viajes.usuario, viajes.cuales, viajes.numero)
		}
	})

	t.Run("sin tipo ni página usa próximos y la página 1", func(t *testing.T) {
		viajes := &viajesEnMemoria{}

		pedirMisViajes(viajes, "pasajera", "")

		if viajes.cuales != dominio.ViajesProximos || viajes.numero != 1 {
			t.Errorf("Listar(%q, %d), quiere próximos y 1", viajes.cuales, viajes.numero)
		}
	})
}

func TestUnViajeDeLaCuenta(t *testing.T) {
	viaje := dominio.Viaje{Codigo: "venta-1", Origen: "Lima", Destino: "Trujillo",
		SaleEn: time.Date(2027, 1, 12, 20, 0, 0, 0, time.UTC), Terminal: "Terminal Plaza Norte", Asientos: []dominio.AsientoDeViaje{{Numero: 2, Piso: 1, Tipo: "Cama 160°"}, {Numero: 3, Piso: 2, Tipo: "Semicama"}}, TotalCentimos: 9000, Estado: dominio.ViajeEmbarcado}
	pruebas := []struct {
		nombre   string
		token    string
		err      error
		codigo   int
		quiere   map[string]any
		llamadas int
	}{
		{nombre: "lee el boleto de la cuenta", token: "pasajera", codigo: 200, llamadas: 1,
			quiere: map[string]any{"codigo": "venta-1", "origen": "Lima", "destino": "Trujillo", "saleEn": "2027-01-12T20:00:00Z",
				"terminal": "Terminal Plaza Norte", "asientos": []any{
					map[string]any{"numero": float64(2), "piso": float64(1), "tipo": "Cama 160°"},
					map[string]any{"numero": float64(3), "piso": float64(2), "tipo": "Semicama"}}, "totalCentimos": float64(9000), "estado": "embarcado",
				"documentos": map[string]any{"boletosListos": []any{}, "comprobanteListo": false}}},
		{nombre: "sin sesión no entra", codigo: 401},
		{nombre: "un boleto ajeno responde que no existe", token: "pasajera", err: dominio.ErrBoletoNoExiste, codigo: 404, llamadas: 1,
			quiere: map[string]any{"error": "No encontramos ese boleto.", "codigo": "boleto-no-existe"}},
		{nombre: "un error inesperado no cuenta detalles", token: "pasajera", err: errors.New("se cayó la base"), codigo: 500, llamadas: 1,
			quiere: map[string]any{"error": "Internal Server Error"}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			viajes := &viajesEnMemoria{unViaje: viaje, err: p.err}

			respuesta := pedirMisViajes(viajes, p.token, "/venta-1")

			if respuesta.Code != p.codigo {
				t.Fatalf("GET mis-viajes/venta-1 = %d %s, quiere %d", respuesta.Code, respuesta.Body, p.codigo)
			}
			if viajes.llamadas != p.llamadas {
				t.Errorf("llamadas al servicio = %d, quiere %d", viajes.llamadas, p.llamadas)
			}
			if p.quiere != nil {
				if diff := cmp.Diff(p.quiere, cuerpoDe(t, respuesta)); diff != "" {
					t.Errorf("cuerpo (-quiere +obtiene):\n%s", diff)
				}
			}
		})
	}

	t.Run("la cuenta sale del token y el código, de la dirección", func(t *testing.T) {
		viajes := &viajesEnMemoria{}

		pedirMisViajes(viajes, "pasajera", "/venta-9")

		if viajes.usuario != "pasajera-1" || viajes.codigo != "venta-9" {
			t.Errorf("Ver(%q, %q), quiere pasajera-1 y venta-9", viajes.usuario, viajes.codigo)
		}
	})
}
