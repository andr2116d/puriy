package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// viajesDelAnio pide lo que ya salio en los ultimos 12 meses, sin paginar: el resumen necesita todo.
const viajesDelAnio = `h.en < $2 AND h.en >= $2::timestamptz - interval '12 months' ORDER BY h.en DESC, v.id`

// ViajesDelAnio lee todos los viajes de la cuenta que salieron en los ultimos 12 meses, anulados
// incluidos: quien resume decide que cuenta y que no.
func (r *Repositorio) ViajesDelAnio(ctx context.Context, titular string, ahora time.Time) ([]dominio.Viaje, error) {
	filas, err := r.pool.Query(ctx, viajesDeCuenta+viajesDelAnio, titular, ahora)
	if err != nil {
		return nil, fmt.Errorf("leer los viajes del ultimo anio de la cuenta: %w", err)
	}
	defer filas.Close()
	viajes := []dominio.Viaje{}
	for filas.Next() {
		var (
			viaje  dominio.Viaje
			estado string
		)
		if err := filas.Scan(&viaje.Codigo, &viaje.Origen, &viaje.Destino, &viaje.SaleEn, &viaje.Asientos, &viaje.TotalCentimos, &estado); err != nil {
			return nil, fmt.Errorf("leer un viaje del ultimo anio de la cuenta: %w", err)
		}
		viaje.Estado = dominio.EstadoDeViaje(estado)
		viajes = append(viajes, viaje)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("leer los viajes del ultimo anio de la cuenta: %w", err)
	}
	return viajes, nil
}
