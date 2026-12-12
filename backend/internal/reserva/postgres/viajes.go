package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// viajesDeCuenta lee las ventas de un titular con sus ciudades y la hora en que el bus pasa por el
// origen. Los asientos de una venta anulada ya no están vendidos, por eso se leen también de los
// anulados. La condición de hora y el orden los pone cada consulta.
const viajesDeCuenta = `
SELECT v.codigo, o.ciudad, d.ciudad, h.en,
	ARRAY(SELECT asiento FROM asientos_vendidos WHERE venta_id = v.id
		UNION SELECT asiento FROM asientos_anulados WHERE venta_id = v.id ORDER BY 1)::int[],
	v.total_centimos,
	CASE
		WHEN EXISTS (SELECT 1 FROM anulaciones a WHERE a.venta_id = v.id) THEN 'anulado'
		WHEN EXISTS (SELECT 1 FROM embarques e WHERE e.venta_id = v.id) THEN 'embarcado'
		ELSE 'pagado'
	END,
	` + documentosDeLaVenta + `
FROM ventas v
JOIN salidas s ON s.id = v.salida_id
CROSS JOIN LATERAL (SELECT s.sale_en + make_interval(mins => (
	SELECT sum(p.minutos_desde_anterior) FROM paradas p WHERE p.ruta_id = s.ruta_id AND p.orden <= v.origen)::int) AS en) h
JOIN paradas po ON po.ruta_id = s.ruta_id AND po.orden = v.origen
JOIN terminales o ON o.id = po.terminal_id
JOIN paradas pd ON pd.ruta_id = s.ruta_id AND pd.orden = v.destino
JOIN terminales d ON d.id = pd.terminal_id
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
	viajes, err := leerViajes(filas)
	if err != nil {
		return nil, fmt.Errorf("leer los viajes %s de la cuenta: %w", cuales, err)
	}
	return viajes, nil
}

// leerViajes lee las filas de viajesDeCuenta, en el orden en que llegan.
func leerViajes(filas pgx.Rows) ([]dominio.Viaje, error) {
	defer filas.Close()
	viajes := []dominio.Viaje{}
	for filas.Next() {
		var (
			viaje  dominio.Viaje
			estado string
		)
		if err := filas.Scan(&viaje.Codigo, &viaje.Origen, &viaje.Destino, &viaje.SaleEn, &viaje.Asientos, &viaje.TotalCentimos, &estado,
			&viaje.Documentos.BoletosListos, &viaje.Documentos.ComprobanteListo); err != nil {
			return nil, err
		}
		viaje.Estado = dominio.EstadoDeViaje(estado)
		viajes = append(viajes, viaje)
	}
	if err := filas.Err(); err != nil {
		return nil, err
	}
	return viajes, nil
}

// MiViaje lee un boleto de la cuenta por su código. Uno de otra cuenta responde igual que uno que
// no existe, para que nadie descubra códigos ajenos.
func (r *Repositorio) MiViaje(ctx context.Context, titular, codigo string) (dominio.Viaje, error) {
	var (
		viaje  dominio.Viaje
		estado string
	)
	err := r.pool.QueryRow(ctx, viajesDeCuenta+`v.codigo = $2`, titular, codigo).
		Scan(&viaje.Codigo, &viaje.Origen, &viaje.Destino, &viaje.SaleEn, &viaje.Asientos, &viaje.TotalCentimos, &estado,
			&viaje.Documentos.BoletosListos, &viaje.Documentos.ComprobanteListo)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Viaje{}, dominio.ErrBoletoNoExiste
	}
	if err != nil {
		return dominio.Viaje{}, fmt.Errorf("leer el viaje de la cuenta: %w", err)
	}
	viaje.Estado = dominio.EstadoDeViaje(estado)
	return viaje, nil
}
