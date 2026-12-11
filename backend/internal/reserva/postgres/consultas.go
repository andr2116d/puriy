package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// compraHecha lee la venta con sus ciudades y la hora en que el bus pasa por el origen. Los asientos
// de una venta anulada ya no están vendidos, por eso se leen también de los anulados.
const compraHecha = `
SELECT v.codigo, o.ciudad, d.ciudad,
	s.sale_en + make_interval(mins => (
		SELECT sum(p.minutos_desde_anterior) FROM paradas p WHERE p.ruta_id = s.ruta_id AND p.orden <= v.origen)::int),
	ARRAY(SELECT asiento FROM asientos_vendidos WHERE venta_id = v.id
		UNION SELECT asiento FROM asientos_anulados WHERE venta_id = v.id ORDER BY 1)::int[],
	v.total_centimos,
	EXISTS (SELECT 1 FROM anulaciones a WHERE a.venta_id = v.id)
FROM ventas v
JOIN salidas s ON s.id = v.salida_id
JOIN paradas po ON po.ruta_id = s.ruta_id AND po.orden = v.origen
JOIN terminales o ON o.id = po.terminal_id
JOIN paradas pd ON pd.ruta_id = s.ruta_id AND pd.orden = v.destino
JOIN terminales d ON d.id = pd.terminal_id
WHERE v.codigo = $1 AND v.huella_documento = $2`

func (r *Repositorio) CompraHecha(ctx context.Context, codigo string, huellaDocumento []byte) (dominio.CompraHecha, error) {
	var compra dominio.CompraHecha
	err := r.pool.QueryRow(ctx, compraHecha, codigo, huellaDocumento).Scan(
		&compra.Codigo, &compra.Origen, &compra.Destino, &compra.SaleEn, &compra.Asientos, &compra.TotalCentimos, &compra.Anulada)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.CompraHecha{}, dominio.ErrCompraNoEncontrada
	}
	if err != nil {
		return dominio.CompraHecha{}, fmt.Errorf("buscar la compra %s: %w", codigo, err)
	}
	return compra, nil
}
