package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

// Todas las paradas de la salida con la hora en que pasa el bus y la terminal que usa esa salida.
const consultaRecorrido = `
WITH ` + horas + `
SELECT h.orden, h.ciudad, te.nombre, s.sale_en + make_interval(mins => h.minutos::int)
FROM salidas s
JOIN horas h ON h.ruta_id = s.ruta_id
LEFT JOIN terminales_de_salida ts ON ts.salida_id = s.id AND ts.orden = h.orden
JOIN terminales te ON te.id = COALESCE(ts.terminal_id, h.terminal_id)
WHERE s.id = $1 AND NOT s.cancelada
ORDER BY h.orden`

// Recorrido lee las paradas de la salida en orden. Si no existe o está cancelada, devuelve
// dominio.ErrViajeNoEncontrado.
func (r *Repositorio) Recorrido(ctx context.Context, salidaID int64) ([]dominio.Parada, error) {
	filas, err := r.pool.Query(ctx, consultaRecorrido, salidaID)
	if err != nil {
		return nil, fmt.Errorf("leer el recorrido de la salida %d: %w", salidaID, err)
	}
	var paradas []dominio.Parada
	var parada dominio.Parada
	_, err = pgx.ForEachRow(filas, []any{&parada.Orden, &parada.Ciudad, &parada.Terminal, &parada.Hora}, func() error {
		parada.Hora = parada.Hora.In(dominio.ZonaLima())
		paradas = append(paradas, parada)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("leer el recorrido de la salida %d: %w", salidaID, err)
	}
	if len(paradas) == 0 {
		return nil, dominio.ErrViajeNoEncontrado
	}
	return paradas, nil
}
