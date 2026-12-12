package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	accesohttp "github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Anulaciones interface {
	Buscar(ctx context.Context, codigo string) (dominio.VentaPorAnular, error)
	// Anular devuelve en qué quedó el dinero de la venta anulada.
	Anular(ctx context.Context, ventaID, motivo, hechoPor string) (dominio.EstadoDeDevolucion, error)
}

type anulacion struct {
	Motivo     string                     `json:"motivo"`
	HechaEn    time.Time                  `json:"hechaEn"`
	Devolucion dominio.EstadoDeDevolucion `json:"devolucion"`
}

type ventaPorAnular struct {
	ID            string     `json:"id"`
	Codigo        string     `json:"codigo"`
	Origen        string     `json:"origen"`
	Destino       string     `json:"destino"`
	SaleEn        time.Time  `json:"saleEn"`
	Asientos      []int      `json:"asientos"`
	TotalCentimos int64      `json:"totalCentimos"`
	VendidaEn     time.Time  `json:"vendidaEn"`
	Canal         caja.Canal `json:"canal"`
	Medio         caja.Medio `json:"medio"`
	Terminal      string     `json:"terminal,omitempty"`
	Embarcada     bool       `json:"embarcada"`
	Anulacion     *anulacion `json:"anulacion,omitempty"`
}

func (m manejador) buscarVenta(w http.ResponseWriter, r *http.Request) {
	v, err := m.anulaciones.Buscar(r.Context(), r.PathValue("codigo"))
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusOK, ventaPorAnular{
		ID: v.ID, Codigo: v.Codigo, Origen: v.Origen, Destino: v.Destino, SaleEn: v.SaleEn, Asientos: v.Asientos, TotalCentimos: v.TotalCentimos,
		VendidaEn: v.VendidaEn, Canal: v.Canal, Medio: v.Medio, Terminal: v.Terminal, Embarcada: v.Embarcada, Anulacion: (*anulacion)(v.Anulacion),
	})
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
