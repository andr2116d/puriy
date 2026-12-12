package httpapi

import (
	"context"
	"net/http"

	accesohttp "github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Resumen interface {
	Ver(ctx context.Context, usuarioID string) (dominio.ResumenDeViajes, error)
}

type rutaDelResumen struct {
	Origen  string `json:"origen"`
	Destino string `json:"destino"`
	Veces   int    `json:"veces"`
}

// resumenDeCuenta deja la ruta y el asiento en null cuando no hay viajes, para que quien lo lee no
// muestre un asiento 0.
type resumenDeCuenta struct {
	Viajes          int             `json:"viajes"`
	TotalCentimos   int64           `json:"totalCentimos"`
	RutaFrecuente   *rutaDelResumen `json:"rutaFrecuente"`
	AsientoMasUsado *int            `json:"asientoMasUsado"`
}

// miResumen resume los últimos 12 meses de quien tiene sesión. La cuenta sale del token verificado.
func (m manejador) miResumen(w http.ResponseWriter, r *http.Request) {
	quien, ok := accesohttp.IdentidadDe(r.Context())
	if !ok {
		pedidoInvalido(w, r)
		return
	}
	resumen, err := m.resumen.Ver(r.Context(), quien.UsuarioID)
	if err != nil {
		responderError(w, r, err)
		return
	}
	cuerpo := resumenDeCuenta{Viajes: resumen.Viajes, TotalCentimos: resumen.TotalCentimos}
	if resumen.RutaFrecuente.Veces > 0 {
		ruta := resumen.RutaFrecuente
		cuerpo.RutaFrecuente = &rutaDelResumen{Origen: ruta.Origen, Destino: ruta.Destino, Veces: ruta.Veces}
	}
	if resumen.AsientoMasUsado > 0 {
		asiento := resumen.AsientoMasUsado
		cuerpo.AsientoMasUsado = &asiento
	}
	responder(w, r, http.StatusOK, cuerpo)
}
