package httpapi

import (
	"context"
	"net/http"
	"time"

	accesohttp "github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Pasajeros interface {
	Listar(ctx context.Context, usuarioID string) ([]dominio.Pasajero, error)
}

type pasajeroFrecuente struct {
	TipoDocumento   string `json:"tipoDocumento"`
	NumeroDocumento string `json:"numeroDocumento"`
	Nombres         string `json:"nombres"`
	Apellidos       string `json:"apellidos"`
	FechaNacimiento string `json:"fechaNacimiento"`
}

// misPasajeros entrega el documento completo porque con él se llena el formulario de la compra. Solo
// lo recibe quien lo escribió antes: la cuenta sale del token verificado.
func (m manejador) misPasajeros(w http.ResponseWriter, r *http.Request) {
	quien, ok := accesohttp.IdentidadDe(r.Context())
	if !ok {
		pedidoInvalido(w, r)
		return
	}
	encontrados, err := m.pasajeros.Listar(r.Context(), quien.UsuarioID)
	if err != nil {
		responderError(w, r, err)
		return
	}
	pasajeros := make([]pasajeroFrecuente, len(encontrados))
	for i, p := range encontrados {
		pasajeros[i] = pasajeroFrecuente{
			TipoDocumento: p.TipoDocumento, NumeroDocumento: p.NumeroDocumento, Nombres: p.Nombres, Apellidos: p.Apellidos,
			FechaNacimiento: p.Nacimiento.Format(time.DateOnly),
		}
	}
	responder(w, r, http.StatusOK, map[string]any{"pasajeros": pasajeros})
}
