package aplicacion

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// LectorDeFrecuentes lee de las ventas de un titular los datos cifrados de las personas que más viajan
// con él, una vez cada una y tal como las escribió la última vez.
type LectorDeFrecuentes interface {
	PasajerosFrecuentes(ctx context.Context, titular string, limite int) ([][]byte, error)
}

type Descifrador interface {
	Descifrar(ctx context.Context, cifrado []byte) ([]byte, error)
}

// MisPasajeros ofrece a quien tiene cuenta las personas con las que suele viajar, para que no vuelva
// a escribir sus datos.
type MisPasajeros struct {
	lector LectorDeFrecuentes
	llaves Descifrador
}

func NuevosMisPasajeros(lector LectorDeFrecuentes, llaves Descifrador) *MisPasajeros {
	return &MisPasajeros{lector: lector, llaves: llaves}
}

func (m *MisPasajeros) Listar(ctx context.Context, usuarioID string) ([]dominio.Pasajero, error) {
	cifrados, err := m.lector.PasajerosFrecuentes(ctx, dominio.TitularDeCuenta(usuarioID), dominio.MaximoDeFrecuentes)
	if err != nil {
		return nil, err
	}
	pasajeros := make([]dominio.Pasajero, len(cifrados))
	for i, cifrado := range cifrados {
		datos, err := m.llaves.Descifrar(ctx, cifrado)
		if err != nil {
			return nil, fmt.Errorf("leer un pasajero frecuente: %w", err)
		}
		if err := json.Unmarshal(datos, &pasajeros[i]); err != nil {
			return nil, fmt.Errorf("leer un pasajero frecuente: %w", err)
		}
		// El asiento era de aquel viaje y no dice nada del próximo.
		pasajeros[i].Asiento = 0
	}
	return pasajeros, nil
}
