package httpapi

import (
	"context"
	"encoding/json"
	"net/http"

	accesohttp "github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Anulaciones interface {
	// Anular devuelve en qué quedó el dinero de la venta anulada.
	Anular(ctx context.Context, ventaID, motivo, hechoPor string) (dominio.EstadoDeDevolucion, error)
}

// anular solo recibe el motivo. Quién anula sale del token verificado y no del cuerpo, así nadie
// anula a nombre de otra persona.
func (m manejador) anular(w http.ResponseWriter, r *http.Request) {
	quien, ok := accesohttp.IdentidadDe(r.Context())
	if !ok {
		pedidoInvalido(w, r)
		return
	}
	var cuerpo struct {
		Motivo string `json:"motivo"`
	}
	lector := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximoCuerpo))
	lector.DisallowUnknownFields()
	if err := lector.Decode(&cuerpo); err != nil {
		pedidoInvalido(w, r)
		return
	}
	estado, err := m.anulaciones.Anular(r.Context(), r.PathValue("venta"), cuerpo.Motivo, quien.UsuarioID)
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusOK, map[string]string{"devolucion": string(estado)})
}
