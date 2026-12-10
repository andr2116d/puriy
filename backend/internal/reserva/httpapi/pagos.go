package httpapi

import (
	"context"
	"net/http"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Pagos interface {
	Resumen(ctx context.Context, compraID, titular string) (dominio.Pago, error)
}

type asientoCobrado struct {
	Numero         int   `json:"numero"`
	PrecioCentimos int64 `json:"precioCentimos"`
}

type pago struct {
	Estado        dominio.EstadoDePago `json:"estado"`
	Codigo        string               `json:"codigo,omitempty"`
	TotalCentimos int64                `json:"totalCentimos"`
	Asientos      []asientoCobrado     `json:"asientos"`
}

// aPago deja afuera la huella y los datos de los pasajeros.
func aPago(p dominio.Pago) pago {
	asientos := make([]asientoCobrado, len(p.Asientos))
	for i, a := range p.Asientos {
		asientos[i] = asientoCobrado{Numero: a.Numero, PrecioCentimos: a.PrecioCentimos}
	}
	return pago{Estado: p.Estado, Codigo: p.Codigo, TotalCentimos: p.MontoCentimos, Asientos: asientos}
}

func (m manejador) resumenDePago(w http.ResponseWriter, r *http.Request) {
	titular, ok := titularDe(r)
	if !ok {
		pedidoInvalido(w, r)
		return
	}
	resumen, err := m.pagos.Resumen(r.Context(), r.PathValue("compra"), titular)
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusOK, aPago(resumen))
}
