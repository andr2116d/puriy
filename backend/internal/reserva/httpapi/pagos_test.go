package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
)

type pagosEnMemoria struct {
	pago  dominio.Pago
	err   error
	token string
}

func (p *pagosEnMemoria) Resumen(context.Context, string, string) (dominio.Pago, error) {
	return p.pago, p.err
}

func (p *pagosEnMemoria) Pagar(_ context.Context, _, _, token string) (dominio.Pago, error) {
	p.token = token
	return p.pago, p.err
}

// pagos es lo que reciben los pedidos de pago en las pruebas.
var pagos httpapi.Pagos = &pagosEnMemoria{}

func TestPago(t *testing.T) {
	t.Cleanup(func() { pagos = &pagosEnMemoria{} })
	asientos := []dominio.AsientoCobrado{{Numero: 12, PrecioCentimos: 4500, Huella: []byte("h"), Datos: []byte("secreto")}}
	vista := []any{map[string]any{"numero": float64(12), "precioCentimos": float64(4500)}}
	pagar := `{"token":"tkn_prueba_aprobada"}`
	pruebas := []struct {
		nombre string
		metodo string
		cuerpo string
		pago   dominio.Pago
		err    error
		estado int
		quiere map[string]any
	}{
		{nombre: "resumen con el precio de cada asiento", metodo: http.MethodGet, estado: 200,
			pago:   dominio.Pago{Estado: dominio.PorPagar, MontoCentimos: 4500, Asientos: asientos},
			quiere: map[string]any{"estado": "pendiente", "totalCentimos": float64(4500), "asientos": vista}},
		{nombre: "aprobado con su código", metodo: http.MethodPost, cuerpo: pagar, estado: 201,
			pago:   dominio.Pago{Estado: dominio.Aprobado, Codigo: "K7Q2MP", MontoCentimos: 4500, Asientos: asientos},
			quiere: map[string]any{"estado": "aprobado", "codigo": "K7Q2MP", "totalCentimos": float64(4500), "asientos": vista}},
		{nombre: "en revisión", metodo: http.MethodPost, cuerpo: pagar, estado: 202,
			pago:   dominio.Pago{Estado: dominio.EnRevision, MontoCentimos: 4500, Asientos: asientos},
			quiere: map[string]any{"estado": "en_revision", "totalCentimos": float64(4500), "asientos": vista}},
		{nombre: "rechazado", metodo: http.MethodPost, cuerpo: pagar, estado: 402, err: dominio.PagoRechazado{Motivo: "Fondos insuficientes"},
			quiere: map[string]any{"codigo": "pago-rechazado", "error": "Fondos insuficientes"}},
		{nombre: "apartados vencidos", metodo: http.MethodPost, cuerpo: pagar, estado: 409, err: dominio.ErrCompraVencida,
			quiere: map[string]any{"codigo": "compra-vencida", "error": "Tus asientos se liberaron. Elígelos de nuevo."}},
		{nombre: "devuelto", metodo: http.MethodPost, cuerpo: pagar, estado: 409, err: dominio.ErrPagoDevuelto,
			quiere: map[string]any{"codigo": "pago-devuelto", "error": "El asiento ya no estaba disponible. Te devolvimos el dinero."}},
		{nombre: "cobro en marcha", metodo: http.MethodPost, cuerpo: pagar, estado: 409, err: dominio.ErrPagoEnCurso,
			quiere: map[string]any{"codigo": "pago-en-curso", "error": "Tu pago se está procesando. Espera unos segundos."}},
		{nombre: "faltan los pasajeros", metodo: http.MethodPost, cuerpo: pagar, estado: 409, err: dominio.ErrFaltanDatos,
			quiere: map[string]any{"codigo": "faltan-datos", "error": "Completa los datos de los pasajeros antes de pagar."}},
		{nombre: "falla la base", metodo: http.MethodPost, cuerpo: pagar, estado: 500, err: errors.New("sin base"),
			quiere: map[string]any{"error": "Internal Server Error"}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			pagos = &pagosEnMemoria{pago: p.pago, err: p.err}

			respuesta := llamar(&apartadosEnMemoria{}, p.metodo, "/api/compras/c-1/pago", p.cuerpo, invitada)

			if respuesta.Code != p.estado {
				t.Errorf("estado = %d, quiere %d", respuesta.Code, p.estado)
			}
			if diff := cmp.Diff(any(p.quiere), cuerpoDe(t, respuesta)); diff != "" {
				t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
			}
		})
	}
}

func TestPagoSinDatosDeTarjeta(t *testing.T) {
	t.Cleanup(func() { pagos = &pagosEnMemoria{} })
	pruebas := []string{
		`{"token":"4111111111111111"}`,
		`{"token":"tkn_prueba_aprobada","numero":"4111 1111 1111 1111"}`,
		`{"token":"tkn_prueba_aprobada","cvv":"123"}`,
		`{"token":"abc"}`,
		`no es JSON`,
	}
	for _, cuerpo := range pruebas {
		cobros := &pagosEnMemoria{}
		pagos = cobros

		respuesta := llamar(&apartadosEnMemoria{}, http.MethodPost, "/api/compras/c-1/pago", cuerpo, invitada)

		if respuesta.Code != http.StatusBadRequest || cobros.token != "" {
			t.Errorf("POST pago %s = %d con token %q, quiere 400 sin cobrar", cuerpo, respuesta.Code, cobros.token)
		}
	}
}
