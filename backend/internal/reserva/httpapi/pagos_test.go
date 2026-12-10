package httpapi_test

import (
	"context"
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
