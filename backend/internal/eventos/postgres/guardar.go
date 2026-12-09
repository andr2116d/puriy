// Package postgres guarda los eventos en PostgreSQL junto con el cambio que los produce, y los
// entrega en orden al trabajador que los publica.
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/andr2116d/puriy/backend/internal/eventos/dominio"
)

// Guardar agrega el evento a la transacción del cambio que lo produce, como la venta. Si la
// transacción se deshace, el evento tampoco queda.
func Guardar(ctx context.Context, tx pgx.Tx, evento dominio.Evento) error {
	_, err := tx.Exec(ctx,
		"INSERT INTO eventos (tema, tipo, grupo, datos) VALUES ($1, $2, $3, $4)",
		evento.Tema(), evento.Tipo(), evento.Grupo(), evento.Datos(),
	)
	if err != nil {
		return fmt.Errorf("guardar el evento %s: %w", evento.Tipo(), err)
	}
	return nil
}
