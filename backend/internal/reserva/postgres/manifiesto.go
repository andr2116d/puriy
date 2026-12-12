package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	manifiesto "github.com/andr2116d/puriy/backend/internal/manifiesto/aplicacion"
)

// Salida lee la ruta y la hora de salida que el manifiesto lleva en su encabezado.
func (r *Repositorio) Salida(ctx context.Context, salidaID int64) (manifiesto.Salida, error) {
	var salida manifiesto.Salida
	err := r.pool.QueryRow(ctx, `SELECT r.nombre, s.sale_en
		FROM salidas s
		JOIN rutas r ON r.id = s.ruta_id
		WHERE s.id = $1`, salidaID).Scan(&salida.Ruta, &salida.SaleEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return manifiesto.Salida{}, manifiesto.ErrSalidaNoExiste
	}
	if err != nil {
		return manifiesto.Salida{}, fmt.Errorf("leer la salida %d: %w", salidaID, err)
	}
	return salida, nil
}
