package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

const consultaPisos = `
SELECT pi.numero, pi.tipo_asiento, (SELECT count(*) FROM asientos a WHERE a.bus_id = pi.bus_id AND a.piso = pi.numero)
FROM salidas s
JOIN pisos pi ON pi.bus_id = s.bus_id
WHERE s.id = $1 AND NOT s.cancelada
ORDER BY pi.numero`

// PisosDelBus lee los pisos del bus que hace la salida. Si la salida no existe o está cancelada,
// devuelve dominio.ErrViajeNoEncontrado.
func (r *Repositorio) PisosDelBus(ctx context.Context, salidaID int64) ([]dominio.PisoDelBus, error) {
	filas, err := r.pool.Query(ctx, consultaPisos, salidaID)
	if err != nil {
		return nil, fmt.Errorf("leer los pisos del bus de la salida %d: %w", salidaID, err)
	}
	pisos, err := pgx.CollectRows(filas, pgx.RowToStructByPos[dominio.PisoDelBus])
	if err != nil {
		return nil, fmt.Errorf("leer los pisos del bus de la salida %d: %w", salidaID, err)
	}
	if len(pisos) == 0 {
		return nil, dominio.ErrViajeNoEncontrado
	}
	return pisos, nil
}

const consultaFotos = `
SELECT f.clave
FROM salidas s
JOIN fotos_bus f ON f.bus_id = s.bus_id
WHERE s.id = $1
ORDER BY f.subida_en, f.clave`

// FotosDelBus lee las claves originales de las fotos del bus de la salida, en el orden en que se
// subieron. Un bus sin fotos devuelve una lista vacía.
func (r *Repositorio) FotosDelBus(ctx context.Context, salidaID int64) ([]string, error) {
	filas, err := r.pool.Query(ctx, consultaFotos, salidaID)
	if err != nil {
		return nil, fmt.Errorf("leer las fotos del bus de la salida %d: %w", salidaID, err)
	}
	claves, err := pgx.CollectRows(filas, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("leer las fotos del bus de la salida %d: %w", salidaID, err)
	}
	return claves, nil
}
