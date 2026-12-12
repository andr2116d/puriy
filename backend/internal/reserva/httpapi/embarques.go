package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	accesohttp "github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
)

type Escaneos interface {
	// Escanear embarca el boleto del código en la salida. Falla con el motivo del rechazo.
	Escanear(ctx context.Context, salidaID int64, codigo, hechoPor string) error
}

// embarcar solo recibe el código escaneado. Quién embarca sale del token verificado y no del cuerpo,
// así nadie embarca a nombre de otro agente.
func (m manejador) embarcar(w http.ResponseWriter, r *http.Request) {
	quien, ok := accesohttp.IdentidadDe(r.Context())
	salida, errSalida := strconv.ParseInt(r.PathValue("salida"), 10, 64)
	var cuerpo struct {
		Codigo string `json:"codigo"`
	}
	lector := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximoCuerpo))
	lector.DisallowUnknownFields()
	if !ok || errors.Join(errSalida, lector.Decode(&cuerpo)) != nil {
		pedidoInvalido(w, r)
		return
	}
	if err := m.escaneos.Escanear(r.Context(), salida, cuerpo.Codigo, quien.UsuarioID); err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusCreated, map[string]string{"estado": "embarcado"})
}
