package postgres

import (
	"context"
	"fmt"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// PasarALaCuenta cambia el dueño en un solo UPDATE: si el evento llega dos veces a la vez, la base
// deja que una de las dos lo haga y la otra ya no encuentra ventas sin cuenta. También pasan las que
// cobró un agente.
func (r *Repositorio) PasarALaCuenta(ctx context.Context, titular string, huellaCorreo, huellaDocumento []byte) (int, error) {
	resultado, err := r.pool.Exec(ctx, `UPDATE ventas SET titular = $1
		WHERE huella_correo = $2 AND huella_documento = $3 AND (starts_with(titular, $4) OR starts_with(titular, $5))`,
		titular, huellaCorreo, huellaDocumento, dominio.PrefijoNavegador, dominio.PrefijoMostrador)
	if err != nil {
		return 0, fmt.Errorf("pasar las compras sin cuenta a la cuenta: %w", err)
	}
	return int(resultado.RowsAffected()), nil
}
