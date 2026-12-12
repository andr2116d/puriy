package aplicacion

import (
	"context"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// LectorDeResumen lee los viajes de los últimos 12 meses de un titular, anulados incluidos.
type LectorDeResumen interface {
	ViajesDelAnio(ctx context.Context, titular string, ahora time.Time) ([]dominio.Viaje, error)
}

// MiResumen atiende a quien tiene cuenta y quiere ver cuánto viajó en el último año.
type MiResumen struct {
	lector LectorDeResumen
	ahora  func() time.Time
}

func NuevoMiResumen(lector LectorDeResumen, ahora func() time.Time) *MiResumen {
	return &MiResumen{lector: lector, ahora: ahora}
}

// Ver resume los viajes de la cuenta de los últimos 12 meses.
func (m *MiResumen) Ver(ctx context.Context, usuarioID string) (dominio.ResumenDeViajes, error) {
	viajes, err := m.lector.ViajesDelAnio(ctx, dominio.TitularDeCuenta(usuarioID), m.ahora())
	if err != nil {
		return dominio.ResumenDeViajes{}, err
	}
	return dominio.ResumirViajes(viajes), nil
}
