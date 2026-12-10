// Package postgres guarda los comprobantes y reserva sus números en PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/comprobante/aplicacion"
)

type Repositorio struct {
	pool *pgxpool.Pool
}

func NuevoRepositorio(pool *pgxpool.Pool) *Repositorio {
	return &Repositorio{pool: pool}
}

// Venta lee la venta con las ciudades de su tramo y sus asientos en orden de número. El id se
// compara como texto, así un id que no es uuid da «no existe» y no un error de la base.
func (r *Repositorio) Venta(ctx context.Context, ventaID string) (aplicacion.Venta, error) {
	venta := aplicacion.Venta{ID: ventaID}
	err := r.pool.QueryRow(ctx, `SELECT v.contacto, tor.ciudad, tde.ciudad
		FROM ventas v
		JOIN salidas s ON s.id = v.salida_id
		JOIN paradas por ON por.ruta_id = s.ruta_id AND por.orden = v.origen
		JOIN terminales tor ON tor.id = por.terminal_id
		JOIN paradas pde ON pde.ruta_id = s.ruta_id AND pde.orden = v.destino
		JOIN terminales tde ON tde.id = pde.terminal_id
		WHERE v.id::text = $1`, ventaID).Scan(&venta.Contacto, &venta.Origen, &venta.Destino)
	if errors.Is(err, pgx.ErrNoRows) {
		return aplicacion.Venta{}, aplicacion.ErrVentaNoExiste
	}
	if err != nil {
		return aplicacion.Venta{}, fmt.Errorf("leer la venta %s: %w", ventaID, err)
	}
	filas, err := r.pool.Query(ctx, `SELECT asiento, precio_centimos, datos FROM asientos_vendidos
		WHERE venta_id::text = $1 ORDER BY asiento`, ventaID)
	if err != nil {
		return aplicacion.Venta{}, fmt.Errorf("leer los asientos de la venta %s: %w", ventaID, err)
	}
	venta.Asientos, err = pgx.CollectRows(filas, pgx.RowToStructByPos[aplicacion.Asiento])
	if err != nil {
		return aplicacion.Venta{}, fmt.Errorf("leer los asientos de la venta %s: %w", ventaID, err)
	}
	return venta, nil
}
