package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	acceso "github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	identidad "github.com/andr2116d/puriy/backend/internal/acceso/dominio"
	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
)

type anulacionesEnMemoria struct {
	porAnular dominio.VentaPorAnular
	estado    dominio.EstadoDeDevolucion
	err       error
	llamadas  int
	venta     string
	motivo    string
	hechoPor  string
}

func (a *anulacionesEnMemoria) Anular(_ context.Context, venta, motivo, hechoPor string) (dominio.EstadoDeDevolucion, error) {
	a.llamadas++
	a.venta, a.motivo, a.hechoPor = venta, motivo, hechoPor
	return a.estado, a.err
}

func (a *anulacionesEnMemoria) Buscar(_ context.Context, codigo string) (dominio.VentaPorAnular, error) {
	a.llamadas++
	a.venta = codigo
	return a.porAnular, a.err
}

// verificadorDeRoles reconoce al token por su nombre: «supervisor», «agente» o «pasajera».
type verificadorDeRoles struct{}

func (verificadorDeRoles) Verificar(_ context.Context, token string) (identidad.Identidad, error) {
	switch token {
	case "supervisor":
		return identidad.Identidad{UsuarioID: "sup-1", Rol: identidad.Supervisor}, nil
	case "agente":
		return identidad.Identidad{UsuarioID: "agente-1", Rol: identidad.AgenteVentas}, nil
	case "pasajera":
		return identidad.Identidad{UsuarioID: "pasajera-1", Rol: identidad.Pasajero}, nil
	}
	return identidad.Identidad{}, identidad.ErrSinSesion
}

func pedirAnulacion(anulaciones *anulacionesEnMemoria, token, cuerpo string) *httptest.ResponseRecorder {
	return pedirVentas(anulaciones, token, http.MethodPost, "/api/ventas/v-1/anulacion", cuerpo)
}

func pedirVentas(anulaciones *anulacionesEnMemoria, token, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	ruteador := http.NewServeMux()
	httpapi.Registrar(ruteador, acceso.NuevaAutorizacion(verificadorDeRoles{}), httpapi.Servicios{Anulaciones: anulaciones}, 0, func() time.Time { return ahora })
	r := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	respuesta := httptest.NewRecorder()
	ruteador.ServeHTTP(respuesta, r)
	return respuesta
}

func TestAnulacion(t *testing.T) {
	const motivo = `{"motivo":"el pasajero no viaja"}`
	pruebas := []struct {
		nombre   string
		token    string
		cuerpo   string
		estado   dominio.EstadoDeDevolucion
		err      error
		codigo   int
		quiere   map[string]any
		llamadas int
	}{
		{nombre: "anula y dice que el dinero se devolvió", token: "supervisor", cuerpo: motivo, estado: dominio.DevolucionHecha,
			codigo: 200, quiere: map[string]any{"devolucion": "devuelta"}, llamadas: 1},
		{nombre: "si la pasarela falla avisa que la devolución está pendiente", token: "supervisor", cuerpo: motivo, estado: dominio.DevolucionPendiente,
			codigo: 200, quiere: map[string]any{"devolucion": "pendiente"}, llamadas: 1},
		{nombre: "lo pagado en efectivo queda en caja", token: "supervisor", cuerpo: motivo, estado: dominio.DevolucionEnCaja,
			codigo: 200, quiere: map[string]any{"devolucion": "en_caja"}, llamadas: 1},
		{nombre: "sin sesión no entra", cuerpo: motivo, codigo: 401},
		{nombre: "un pasajero no puede anular", token: "pasajera", cuerpo: motivo, codigo: 403},
		{nombre: "un agente de ventas no puede anular", token: "agente", cuerpo: motivo, codigo: 403},
		{nombre: "sin motivo es un pedido inválido", token: "supervisor", cuerpo: `{}`, err: dominio.ErrFaltaMotivo, codigo: 400,
			quiere: map[string]any{"error": "Escribe el motivo de la anulación.", "codigo": "falta-motivo"}, llamadas: 1},
		{nombre: "sin efectivo en la terminal dice qué hacer", token: "supervisor", cuerpo: motivo, err: dominio.ErrSinEfectivo, codigo: 409,
			quiere: map[string]any{"error": "Ninguna caja abierta de esa terminal tiene el efectivo por devolver. Pide que abran una con ese monto e inténtalo otra vez.", "codigo": "sin-efectivo"}, llamadas: 1},
		{nombre: "un motivo muy largo es un pedido inválido", token: "supervisor", cuerpo: motivo, err: dominio.ErrMotivoLargo, codigo: 400,
			quiere: map[string]any{"error": "Resume el motivo en 80 caracteres o menos.", "codigo": "motivo-largo"}, llamadas: 1},
		{nombre: "un cuerpo que no es JSON se rechaza antes de anular", token: "supervisor", cuerpo: `no es json`, codigo: 400,
			quiere: map[string]any{"error": "El pedido no es válido."}},
		{nombre: "quien anula no viene en el cuerpo", token: "supervisor", cuerpo: `{"motivo":"x","hechoPor":"otro"}`, codigo: 400,
			quiere: map[string]any{"error": "El pedido no es válido."}},
		{nombre: "un pasajero que ya embarcó no se anula", token: "supervisor", cuerpo: motivo, err: dominio.ErrYaEmbarco, codigo: 409,
			quiere: map[string]any{"error": "El pasajero ya embarcó.", "codigo": "ya-embarco"}, llamadas: 1},
		{nombre: "una venta ya anulada responde 409", token: "supervisor", cuerpo: motivo, err: dominio.ErrVentaAnulada, codigo: 409,
			quiere: map[string]any{"error": "La venta ya está anulada.", "codigo": "venta-anulada"}, llamadas: 1},
		{nombre: "una venta que no existe responde 404", token: "supervisor", cuerpo: motivo, err: dominio.ErrVentaNoExiste, codigo: 404,
			quiere: map[string]any{"error": "La venta no existe.", "codigo": "venta-no-existe"}, llamadas: 1},
		{nombre: "un error inesperado no cuenta detalles", token: "supervisor", cuerpo: motivo, err: errors.New("se cayó la base"), codigo: 500,
			quiere: map[string]any{"error": "Internal Server Error"}, llamadas: 1},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			anulaciones := &anulacionesEnMemoria{estado: p.estado, err: p.err}

			respuesta := pedirAnulacion(anulaciones, p.token, p.cuerpo)

			if respuesta.Code != p.codigo {
				t.Fatalf("POST anulación = %d %s, quiere %d", respuesta.Code, respuesta.Body, p.codigo)
			}
			if anulaciones.llamadas != p.llamadas {
				t.Errorf("llamadas al servicio = %d, quiere %d", anulaciones.llamadas, p.llamadas)
			}
			if p.quiere != nil {
				if diff := cmp.Diff(p.quiere, cuerpoDe(t, respuesta)); diff != "" {
					t.Errorf("cuerpo (-quiere +obtiene):\n%s", diff)
				}
			}
		})
	}

	t.Run("la venta y el motivo vienen del pedido y quién anula, del token", func(t *testing.T) {
		anulaciones := &anulacionesEnMemoria{estado: dominio.DevolucionHecha}

		pedirAnulacion(anulaciones, "supervisor", motivo)

		if anulaciones.venta != "v-1" || anulaciones.motivo != "el pasajero no viaja" || anulaciones.hechoPor != "sup-1" {
			t.Errorf("Anular(%q, %q, %q), quiere v-1, el motivo y sup-1", anulaciones.venta, anulaciones.motivo, anulaciones.hechoPor)
		}
	})
}

func TestBuscarVentaPorAnular(t *testing.T) {
	porAnular := dominio.VentaPorAnular{
		ID: "v-1", Codigo: "K7Q2MP", Origen: "Lima", Destino: "Trujillo", SaleEn: ahora, Asientos: []int{7, 8}, TotalCentimos: 90_00,
		VendidaEn: ahora, Canal: caja.Terminal, Medio: caja.Efectivo, Terminal: "Terminal Lima",
	}
	const ruta = "/api/ventas/K7Q2MP"

	t.Run("solo el supervisor la ve", func(t *testing.T) {
		for token, codigo := range map[string]int{"": 401, "pasajera": 403, "agente": 403, "supervisor": 200} {
			if respuesta := pedirVentas(&anulacionesEnMemoria{porAnular: porAnular}, token, http.MethodGet, ruta, ""); respuesta.Code != codigo {
				t.Errorf("GET %s con %q = %d, quiere %d", ruta, token, respuesta.Code, codigo)
			}
		}
	})

	t.Run("muestra la venta y no dice nada de una anulación que no hubo", func(t *testing.T) {
		cuando := ahora.Format(time.RFC3339)
		quiere := map[string]any{
			"id": "v-1", "codigo": "K7Q2MP", "origen": "Lima", "destino": "Trujillo", "saleEn": cuando, "asientos": []any{7.0, 8.0}, "totalCentimos": 9000.0,
			"vendidaEn": cuando, "canal": "terminal", "medio": "efectivo", "terminal": "Terminal Lima", "embarcada": false,
		}
		anulaciones := &anulacionesEnMemoria{porAnular: porAnular}
		if diff := cmp.Diff(quiere, cuerpoDe(t, pedirVentas(anulaciones, "supervisor", http.MethodGet, ruta, ""))); diff != "" || anulaciones.venta != "K7Q2MP" {
			t.Errorf("GET %s buscó %q (-quiere +obtenido):\n%s", ruta, anulaciones.venta, diff)
		}
	})

	t.Run("una ya anulada lleva su registro", func(t *testing.T) {
		anulada := porAnular
		anulada.Anulacion = &dominio.Anulacion{Motivo: "no viaja", HechaEn: ahora, Devolucion: dominio.DevolucionEnCaja}
		quiere := map[string]any{"motivo": "no viaja", "hechaEn": ahora.Format(time.RFC3339), "devolucion": "en_caja"}
		cuerpo, _ := cuerpoDe(t, pedirVentas(&anulacionesEnMemoria{porAnular: anulada}, "supervisor", http.MethodGet, ruta, "")).(map[string]any)
		if diff := cmp.Diff(any(quiere), cuerpo["anulacion"]); diff != "" {
			t.Errorf("anulacion (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("una que no existe responde 404", func(t *testing.T) {
		if respuesta := pedirVentas(&anulacionesEnMemoria{err: dominio.ErrVentaNoExiste}, "supervisor", http.MethodGet, ruta, ""); respuesta.Code != 404 {
			t.Errorf("GET %s = %d, quiere 404", ruta, respuesta.Code)
		}
	})
}
