package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Pagos interface {
	Resumen(ctx context.Context, compraID, titular string) (dominio.Pago, error)
	Pagar(ctx context.Context, compraID, titular, token string) (dominio.Pago, error)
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

// pagar solo acepta el token que entrega la pasarela. Un pedido con datos de tarjeta se rechaza
// antes de leerlo y no se escribe en ningún lado.
func (m manejador) pagar(w http.ResponseWriter, r *http.Request) {
	titular, ok := titularDe(r)
	texto, errLectura := io.ReadAll(http.MaxBytesReader(w, r.Body, maximoCuerpo))
	if !ok || errLectura != nil {
		pedidoInvalido(w, r)
		return
	}
	if dominio.PareceTarjeta(string(texto)) {
		responder(w, r, http.StatusBadRequest, map[string]string{"error": "Los datos de la tarjeta no se envían a Puriy.", "codigo": "tarjeta"})
		return
	}
	var cuerpo struct {
		Token string `json:"token"`
	}
	lector := json.NewDecoder(bytes.NewReader(texto))
	lector.DisallowUnknownFields()
	if err := lector.Decode(&cuerpo); err != nil || !strings.HasPrefix(cuerpo.Token, "tkn_") {
		pedidoInvalido(w, r)
		return
	}
	hecho, err := m.pagos.Pagar(r.Context(), r.PathValue("compra"), titular, cuerpo.Token)
	if err != nil {
		responderVentaFallida(w, r, err)
		return
	}
	estado := http.StatusCreated
	if hecho.Estado == dominio.EnRevision {
		estado = http.StatusAccepted
	}
	responder(w, r, estado, aPago(hecho))
}
