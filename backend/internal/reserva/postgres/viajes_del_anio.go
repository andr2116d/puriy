package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// viajesDelAnio pide lo que salió en los últimos 12 meses y lo comprado que todavía no sale, sin
// paginar: el resumen necesita todo y una compra nueva cuenta desde que se paga.
const viajesDelAnio = `h.en >= $2::timestamptz - interval '12 months' ORDER BY h.en DESC, v.id`

// ViajesDelAnio lee todos los viajes de la cuenta desde hace 12 meses, también los que vienen y los
// anulados: quien resume decide qué cuenta y qué no.
func (r *Repositorio) ViajesDelAnio(ctx context.Context, titular string, ahora time.Time) ([]dominio.Viaje, error) {
	filas, err := r.pool.Query(ctx, viajesDeCuenta+viajesDelAnio, titular, ahora)
	if err != nil {
		return nil, fmt.Errorf("leer los viajes del último año de la cuenta: %w", err)
	}
	viajes, err := pgx.CollectRows(filas, leerViaje)
	if err != nil {
		return nil, fmt.Errorf("leer los viajes del último año de la cuenta: %w", err)
	}
	return viajes, nil
}
