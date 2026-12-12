package httpapi_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	acceso "github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
)

type mostradorEnMemoria struct {
	err    error
	agente string
	medio  caja.Medio
	monto  int64
}

func (m *mostradorEnMemoria) Vender(_ context.Context, _, agenteID string, medio caja.Medio, monto int64) (dominio.Pago, error) {
	m.agente, m.medio, m.monto = agenteID, medio, monto
	return dominio.Pago{Estado: dominio.Aprobado, Codigo: "K7Q2MP", MontoCentimos: monto, Asientos: []dominio.AsientoCobrado{{Numero: 1, PrecioCentimos: monto}}}, m.err
}

func (m *mostradorEnMemoria) Enlazar(_ context.Context, compraID, agenteID string) (aplicacion.EnlaceDePago, error) {
	m.agente = agenteID
	return aplicacion.EnlaceDePago{Direccion: "https://puriy.pe/pagar/" + compraID + "#s", MontoCentimos: 45_00, VenceEn: ahora.Add(15 * time.Minute), CorreoEnviado: true}, m.err
}

func enElMostrador(mostrador *mostradorEnMemoria, token, ruta, cuerpo string) *httptest.ResponseRecorder {
	ruteador := http.NewServeMux()
	httpapi.Registrar(ruteador, acceso.NuevaAutorizacion(verificadorDeRoles{}), httpapi.Servicios{Mostrador: mostrador}, 0, func() time.Time { return ahora })
	r := httptest.NewRequest(http.MethodPost, ruta, strings.NewReader(cuerpo))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	respuesta := httptest.NewRecorder()
	ruteador.ServeHTTP(respuesta, r)
	return respuesta
}

const enEfectivo = `{"medio":"efectivo","montoCentimos":4500}`

func TestVenderEnLaTerminal(t *testing.T) {
	t.Run("el agente anota el medio y el monto, y recibe el código", func(t *testing.T) {
		mostrador := &mostradorEnMemoria{}

		respuesta := enElMostrador(mostrador, "agente", "/api/compras/c-1/venta", enEfectivo)

		quiere := map[string]any{"estado": "aprobado", "codigo": "K7Q2MP", "totalCentimos": 4500.0, "asientos": []any{map[string]any{"numero": 1.0, "precioCentimos": 4500.0}}}
		if diff := cmp.Diff(quiere, cuerpoDe(t, respuesta)); diff != "" || respuesta.Code != http.StatusCreated {
			t.Errorf("POST venta = %d (-quiere +obtenido):\n%s", respuesta.Code, diff)
		}
		if mostrador.agente != "agente-1" || mostrador.medio != caja.Efectivo || mostrador.monto != 45_00 {
			t.Errorf("Vender() recibió %+v", mostrador)
		}
	})

	pruebas := []struct {
		nombre string
		token  string
		cuerpo string
		err    error
		codigo int
		regla  string
	}{
		{nombre: "sin sesión", cuerpo: enEfectivo, codigo: 401},
		{nombre: "un pasajero no vende", token: "pasajera", cuerpo: enEfectivo, codigo: 403},
		{nombre: "un supervisor no vende", token: "supervisor", cuerpo: enEfectivo, codigo: 403},
		{nombre: "no se elige la terminal a mano", token: "agente", cuerpo: `{"medio":"efectivo","montoCentimos":4500,"terminal":9}`, codigo: 400},
		{nombre: "sin caja abierta", token: "agente", cuerpo: enEfectivo, err: caja.ErrSinCaja, codigo: 409, regla: "sin-caja"},
		{nombre: "el total cambió", token: "agente", cuerpo: enEfectivo, err: dominio.ErrMontoDistinto, codigo: 409, regla: "monto-distinto"},
		{nombre: "un medio desconocido", token: "agente", cuerpo: enEfectivo, err: caja.ErrMontoInvalido, codigo: 400, regla: "medio-invalido"},
		{nombre: "los asientos se liberaron", token: "agente", cuerpo: enEfectivo, err: dominio.ErrCompraVencida, codigo: 409, regla: "compra-vencida"},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			respuesta := enElMostrador(&mostradorEnMemoria{err: p.err}, p.token, "/api/compras/c-1/venta", p.cuerpo)
			if respuesta.Code != p.codigo || !strings.Contains(respuesta.Body.String(), p.regla) {
				t.Errorf("POST venta = %d %s, quiere %d %s", respuesta.Code, respuesta.Body, p.codigo, p.regla)
			}
		})
	}
}

func TestMandarEnlaceDePago(t *testing.T) {
	mostrador := &mostradorEnMemoria{}

	respuesta := enElMostrador(mostrador, "agente", "/api/compras/c-1/enlace", "")

	quiere := map[string]any{"direccion": "https://puriy.pe/pagar/c-1#s", "montoCentimos": 4500.0, "segundosRestantes": 900.0, "correoEnviado": true}
	if diff := cmp.Diff(quiere, cuerpoDe(t, respuesta)); diff != "" || respuesta.Code != http.StatusCreated || mostrador.agente != "agente-1" {
		t.Errorf("POST enlace = %d (-quiere +obtenido):\n%s", respuesta.Code, diff)
	}
	if respuesta := enElMostrador(&mostradorEnMemoria{}, "pasajera", "/api/compras/c-1/enlace", ""); respuesta.Code != http.StatusForbidden {
		t.Errorf("POST enlace de un pasajero = %d, quiere 403", respuesta.Code)
	}
}

// La alarma cuenta la línea «venta fallida»: si cambia el texto, deja de avisar.
func TestAnotarVentaFallida(t *testing.T) {
	for _, p := range []struct {
		nombre string
		err    error
		anota  bool
	}{
		{"la base no responde", errors.New("sin conexión"), true},
		{"se cobró y hubo que devolver", dominio.ErrPagoDevuelto, true},
		{"el banco rechazó la tarjeta", dominio.PagoRechazado{Motivo: "Fondos insuficientes"}, false},
		{"el asiento se ocupó", dominio.ErrAsientoOcupado, false},
	} {
		t.Run(p.nombre, func(t *testing.T) {
			var registro bytes.Buffer
			anterior := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&registro, nil)))
			defer slog.SetDefault(anterior)

			enElMostrador(&mostradorEnMemoria{err: p.err}, "agente", "/api/compras/c-1/venta", enEfectivo)

			if anotada := strings.Contains(registro.String(), `"msg":"venta fallida"`); anotada != p.anota {
				t.Errorf("venta fallida anotada = %v, quiere %v:\n%s", anotada, p.anota, registro.String())
			}
		})
	}
}
