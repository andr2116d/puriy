package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	accesohttp "github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Consultas interface {
	BuscarCompra(ctx context.Context, conexion string, consulta dominio.Consulta) (dominio.CompraHecha, error)
}

type consulta struct {
	Codigo          string `json:"codigo"`
	TipoDocumento   string `json:"tipoDocumento"`
	NumeroDocumento string `json:"numeroDocumento"`
}

type compraHecha struct {
	Codigo        string    `json:"codigo"`
	Origen        string    `json:"origen"`
	Destino       string    `json:"destino"`
	SaleEn        time.Time `json:"saleEn"`
	Asientos      []int     `json:"asientos"`
	TotalCentimos int64     `json:"totalCentimos"`
	Anulada       bool      `json:"anulada"`
}

// buscarCompra recibe el código y el documento en el cuerpo y no en la dirección, para que no
// queden en el historial del navegador ni en los registros de CloudFront.
func (m manejador) buscarCompra(w http.ResponseWriter, r *http.Request) {
	var cuerpo consulta
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximoCuerpo)).Decode(&cuerpo); err != nil {
		pedidoInvalido(w, r)
		return
	}
	encontrada, err := m.consultas.BuscarCompra(r.Context(), accesohttp.Conexion(r, m.proxies), dominio.Consulta(cuerpo))
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusOK, compraHecha(encontrada))
}
