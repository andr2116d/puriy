package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// asientosDelViaje son los asientos de la venta con su piso y su tipo en el bus de la salida. Los de
// una venta anulada ya no están vendidos, por eso se leen también de los anulados, y los de un pago en
// revisión todavía no, así que salen de la copia de lo que se cobra.
const asientosDelViaje = `(
	SELECT COALESCE(jsonb_agg(jsonb_build_object('numero', n.asiento, 'piso', COALESCE(b.piso, 0), 'tipo', COALESCE(pi.tipo_asiento, '')) ORDER BY n.asiento), '[]')
	FROM (SELECT asiento FROM asientos_vendidos WHERE venta_id = v.id
		UNION SELECT asiento FROM asientos_anulados WHERE venta_id = v.id
		UNION SELECT (cobrado->>'Numero')::int FROM jsonb_array_elements(v.cobrados) cobrado) n
	LEFT JOIN asientos b ON b.bus_id = s.bus_id AND b.numero = n.asiento
	LEFT JOIN pisos pi ON pi.bus_id = b.bus_id AND pi.numero = b.piso)`

// viajesDeCuenta lee las ventas de un titular y sus pagos en revisión, que al confirmarse pasan a ser
// ventas, con sus ciudades, la hora en que el bus pasa por el
// origen y la terminal donde se sube, que es la de la salida si cambia la de la ruta. La condición de
// hora y el orden los pone cada consulta.
const viajesDeCuenta = `
SELECT v.codigo, o.ciudad, d.ciudad, t.nombre, h.en, ` + asientosDelViaje + `,
	v.total_centimos,
	CASE
		WHEN v.cobrados IS NOT NULL THEN 'en_revision'
		WHEN EXISTS (SELECT 1 FROM anulaciones a WHERE a.venta_id = v.id) THEN 'anulado'
		WHEN EXISTS (SELECT 1 FROM embarques e WHERE e.venta_id = v.id) THEN 'embarcado'
		ELSE 'pagado'
	END,
	` + documentosDeLaVenta + `
FROM (
	SELECT id, codigo, salida_id, origen, destino, titular, total_centimos, NULL::jsonb AS cobrados FROM ventas
	UNION ALL
	SELECT id, '', salida_id, origen, destino, titular, monto_centimos, detalle->'Asientos' FROM pagos WHERE estado = 'en_revision'
) v
JOIN salidas s ON s.id = v.salida_id
CROSS JOIN LATERAL (SELECT s.sale_en + make_interval(mins => (
	SELECT sum(p.minutos_desde_anterior) FROM paradas p WHERE p.ruta_id = s.ruta_id AND p.orden <= v.origen)::int) AS en) h
JOIN paradas po ON po.ruta_id = s.ruta_id AND po.orden = v.origen
JOIN terminales o ON o.id = po.terminal_id
JOIN paradas pd ON pd.ruta_id = s.ruta_id AND pd.orden = v.destino
JOIN terminales d ON d.id = pd.terminal_id
LEFT JOIN terminales_de_salida r ON r.salida_id = s.id AND r.orden = v.origen
JOIN terminales t ON t.id = COALESCE(r.terminal_id, po.terminal_id)
WHERE v.titular = $1 AND `

const (
	// Lo que viene se lee del más cercano al más lejano.
	viajesProximos = `h.en >= $2 ORDER BY h.en, v.id LIMIT $3 OFFSET $4`
	// Lo que pasó se lee de lo más reciente hacia atrás y solo de los últimos 12 meses.
	viajesAnteriores = `h.en < $2 AND h.en >= $2::timestamptz - interval '12 months' ORDER BY h.en DESC, v.id LIMIT $3 OFFSET $4`
)

// MisViajes lee de a poco los viajes de la cuenta: limite es cuántos y saltar cuántos ya se leyeron.
func (r *Repositorio) MisViajes(ctx context.Context, titular string, ahora time.Time, cuales dominio.CualesViajes, limite, saltar int) ([]dominio.Viaje, error) {
	var consulta string
	switch cuales {
	case dominio.ViajesProximos:
		consulta = viajesDeCuenta + viajesProximos
	case dominio.ViajesAnteriores:
		consulta = viajesDeCuenta + viajesAnteriores
	default:
		return nil, fmt.Errorf("viajes %q desconocidos", cuales)
	}
	filas, err := r.pool.Query(ctx, consulta, titular, ahora, limite, saltar)
	if err != nil {
		return nil, fmt.Errorf("leer los viajes %s de la cuenta: %w", cuales, err)
	}
	viajes, err := pgx.CollectRows(filas, leerViaje)
	if err != nil {
		return nil, fmt.Errorf("leer los viajes %s de la cuenta: %w", cuales, err)
	}
	return viajes, nil
}

// leerViaje lee una fila de viajesDeCuenta.
func leerViaje(fila pgx.CollectableRow) (dominio.Viaje, error) {
	var viaje dominio.Viaje
	err := fila.Scan(&viaje.Codigo, &viaje.Origen, &viaje.Destino, &viaje.Terminal, &viaje.SaleEn, &viaje.Asientos,
		&viaje.TotalCentimos, &viaje.Estado, &viaje.Documentos.BoletosListos, &viaje.Documentos.ComprobanteListo)
	return viaje, err
}

// MiViaje lee un boleto de la cuenta por su código. Uno de otra cuenta responde igual que uno que
// no existe, para que nadie descubra códigos ajenos.
func (r *Repositorio) MiViaje(ctx context.Context, titular, codigo string) (dominio.Viaje, error) {
	filas, err := r.pool.Query(ctx, viajesDeCuenta+`v.codigo = $2`, titular, codigo)
	if err != nil {
		return dominio.Viaje{}, fmt.Errorf("leer el viaje de la cuenta: %w", err)
	}
	viaje, err := pgx.CollectExactlyOneRow(filas, leerViaje)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Viaje{}, dominio.ErrBoletoNoExiste
	}
	if err != nil {
		return dominio.Viaje{}, fmt.Errorf("leer el viaje de la cuenta: %w", err)
	}
	return viaje, nil
}
