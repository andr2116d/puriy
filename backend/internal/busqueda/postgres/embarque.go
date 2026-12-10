package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

const consultaTerminalDeEmbarque = `
SELECT te.nombre, te.ciudad, te.direccion, te.referencia
FROM salidas s
JOIN paradas p ON p.ruta_id = s.ruta_id AND p.orden = $2
LEFT JOIN terminales_de_salida ts ON ts.salida_id = s.id AND ts.orden = p.orden
JOIN terminales te ON te.id = COALESCE(ts.terminal_id, p.terminal_id)
WHERE s.id = $1 AND NOT s.cancelada`

// TerminalDeEmbarque lee la terminal donde la salida para en esa parada, la de la ruta o la que eligió
// la salida. Si la salida o la parada no existen, devuelve dominio.ErrViajeNoEncontrado.
func (r *Repositorio) TerminalDeEmbarque(ctx context.Context, salidaID int64, sube int) (dominio.TerminalDeEmbarque, error) {
	var terminal dominio.TerminalDeEmbarque
	err := r.pool.QueryRow(ctx, consultaTerminalDeEmbarque, salidaID, sube).
		Scan(&terminal.Nombre, &terminal.Ciudad, &terminal.Direccion, &terminal.Referencia)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.TerminalDeEmbarque{}, dominio.ErrViajeNoEncontrado
	}
	if err != nil {
		return dominio.TerminalDeEmbarque{}, fmt.Errorf("leer la terminal de embarque de la salida %d: %w", salidaID, err)
	}
	return terminal, nil
}
