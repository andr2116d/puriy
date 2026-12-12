package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// pasajerosFrecuentes reconoce a cada persona por la huella de su documento. Sale de las ventas que ya
// se guardan, así los datos de terceros no quedan copiados en otra tabla, y una venta anulada no
// cuenta porque sus asientos ya no están vendidos.
const pasajerosFrecuentes = `
SELECT (array_agg(av.datos ORDER BY v.creado_en DESC))[1]
FROM ventas v
JOIN asientos_vendidos av ON av.venta_id = v.id
WHERE v.titular = $1 AND av.huella IS NOT NULL AND av.datos IS NOT NULL
GROUP BY av.huella
ORDER BY count(*) DESC, max(v.creado_en) DESC
LIMIT $2`

func (r *Repositorio) PasajerosFrecuentes(ctx context.Context, titular string, limite int) ([][]byte, error) {
	filas, err := r.pool.Query(ctx, pasajerosFrecuentes, titular, limite)
	if err != nil {
		return nil, fmt.Errorf("leer los pasajeros frecuentes: %w", err)
	}
	datos, err := pgx.CollectRows(filas, pgx.RowTo[[]byte])
	if err != nil {
		return nil, fmt.Errorf("leer los pasajeros frecuentes: %w", err)
	}
	return datos, nil
}
