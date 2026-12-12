package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	accesohttp "github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Mostrador interface {
	Vender(ctx context.Context, compraID, agenteID string, medio caja.Medio, montoCentimos int64) (dominio.Pago, error)
	Enlazar(ctx context.Context, compraID, agenteID string) (aplicacion.EnlaceDePago, error)
}

// vender anota lo que el agente recibió en la terminal. Quién vende sale del token y desde dónde, de
// su caja, así ninguno de los dos se puede escribir a mano.
func (m manejador) vender(w http.ResponseWriter, r *http.Request) {
	quien, ok := accesohttp.IdentidadDe(r.Context())
	var cuerpo struct {
		Medio         caja.Medio `json:"medio"`
		MontoCentimos int64      `json:"montoCentimos"`
	}
	lector := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximoCuerpo))
	lector.DisallowUnknownFields()
	if err := lector.Decode(&cuerpo); err != nil || !ok {
		pedidoInvalido(w, r)
		return
	}
	vendido, err := m.mostrador.Vender(r.Context(), r.PathValue("compra"), quien.UsuarioID, cuerpo.Medio, cuerpo.MontoCentimos)
	if err != nil {
		responderVentaFallida(w, r, err)
		return
	}
	responder(w, r, http.StatusCreated, aPago(vendido))
}

// enlazar no recibe nada: el enlace va al correo que el cliente dio con sus datos.
func (m manejador) enlazar(w http.ResponseWriter, r *http.Request) {
	quien, ok := accesohttp.IdentidadDe(r.Context())
	if !ok {
		pedidoInvalido(w, r)
		return
	}
	enlace, err := m.mostrador.Enlazar(r.Context(), r.PathValue("compra"), quien.UsuarioID)
	if err != nil {
		responderVentaFallida(w, r, err)
		return
	}
	responder(w, r, http.StatusCreated, struct {
		Direccion         string `json:"direccion"`
		MontoCentimos     int64  `json:"montoCentimos"`
		SegundosRestantes int    `json:"segundosRestantes"`
		CorreoEnviado     bool   `json:"correoEnviado"`
	}{enlace.Direccion, enlace.MontoCentimos, int(enlace.VenceEn.Sub(m.ahora()).Seconds()), enlace.CorreoEnviado})
}

// responderVentaFallida anota «venta fallida» si la venta no terminó por un error de Puriy, que es lo
// que cuenta la alarma. Una regla que se cumplió, como un asiento ocupado o una tarjeta rechazada, no
// es una falla; devolver el dinero porque el asiento se perdió sí lo es.
func responderVentaFallida(w http.ResponseWriter, r *http.Request, err error) {
	if !esRegla(err) || errors.Is(err, dominio.ErrPagoDevuelto) {
		slog.ErrorContext(r.Context(), "venta fallida", "ruta", r.Pattern, "error", err)
	}
	responderError(w, r, err)
}
