// Package postgres lee de PostgreSQL los viajes que se ofrecen en la búsqueda.
package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

type Repositorio struct {
	pool *pgxpool.Pool
}

func NuevoRepositorio(pool *pgxpool.Pool) *Repositorio {
	return &Repositorio{pool: pool}
}

// horas da la hora de cada parada como los minutos acumulados desde la primera. La ciudad la fija
// la ruta; la terminal puede ser otra de la misma ciudad si la salida la cambió.
const horas = `
horas AS (
	SELECT p.ruta_id, p.orden, p.terminal_id, te.ciudad,
		sum(p.minutos_desde_anterior) OVER (PARTITION BY p.ruta_id ORDER BY p.orden) AS minutos
	FROM paradas p
	JOIN terminales te ON te.id = p.terminal_id
)`

// asientoTomado dice si el asiento a de la salida del tramo t ya no se puede ofrecer: está vendido o
// apartado por una compra que no venció, en un tramo que se cruza con t aunque empiece o termine en
// otra parada.
const asientoTomado = `(
	EXISTS (SELECT 1 FROM asientos_vendidos v
		WHERE v.salida_id = t.salida_id AND v.asiento = a.numero AND v.origen < t.baja AND v.destino > t.sube)
	OR EXISTS (SELECT 1 FROM apartados ap JOIN compras c ON c.id = ap.compra_id
		WHERE ap.salida_id = t.salida_id AND ap.asiento = a.numero AND ap.origen < t.baja AND ap.destino > t.sube
			AND c.vence_en > now())
)`

// La ciudad se compara sin importar mayúsculas, como al revisar que el origen y el destino sean
// distintos. Un origen o destino nulo vale cualquier ciudad, para armar las conexiones.
const consultaViajes = `
WITH ` + horas + `,
tramos AS (
	SELECT s.id AS salida_id, s.bus_id, o.orden AS sube, d.orden AS baja, o.ciudad AS ciudad_sube,
		d.ciudad AS ciudad_baja,
		s.sale_en + make_interval(mins => o.minutos::int) AS sube_en,
		s.sale_en + make_interval(mins => d.minutos::int) AS baja_en,
		COALESCE(ro.terminal_id, o.terminal_id) AS terminal_sube,
		COALESCE(rd.terminal_id, d.terminal_id) AS terminal_baja
	FROM salidas s
	JOIN horas o ON o.ruta_id = s.ruta_id AND ($1::text IS NULL OR lower(o.ciudad) = lower($1))
	JOIN horas d ON d.ruta_id = s.ruta_id AND ($2::text IS NULL OR lower(d.ciudad) = lower($2)) AND d.orden > o.orden
	LEFT JOIN terminales_de_salida ro ON ro.salida_id = s.id AND ro.orden = o.orden
	LEFT JOIN terminales_de_salida rd ON rd.salida_id = s.id AND rd.orden = d.orden
	WHERE NOT s.cancelada AND tstzrange(s.sale_en, s.llega_en) && tstzrange($3, $4)
)
SELECT t.salida_id, t.sube, t.ciudad_sube, ts.nombre, t.sube_en, t.baja, t.ciudad_baja, td.nombre, t.baja_en,
	array_agg(f.tipo_asiento ORDER BY f.precio_centimos, f.tipo_asiento),
	array_agg(f.precio_centimos ORDER BY f.precio_centimos, f.tipo_asiento),
	(SELECT count(*) FROM asientos a WHERE a.bus_id = t.bus_id AND NOT ` + asientoTomado + `)
FROM tramos t
JOIN terminales ts ON ts.id = t.terminal_sube
JOIN terminales td ON td.id = t.terminal_baja
JOIN tarifas f ON f.salida_id = t.salida_id AND f.origen = t.sube AND f.destino = t.baja
	AND EXISTS (SELECT 1 FROM pisos pi WHERE pi.bus_id = t.bus_id AND pi.tipo_asiento = f.tipo_asiento)
WHERE t.sube_en >= $3 AND t.sube_en < $4
GROUP BY t.salida_id, t.bus_id, t.sube, t.ciudad_sube, ts.nombre, t.sube_en, t.baja, t.ciudad_baja, td.nombre, t.baja_en
ORDER BY t.sube_en, t.salida_id`

// Viajes devuelve las salidas que pasan por origen y después por destino, con la hora en el origen
// dentro de [desde, hasta), ordenadas por esa hora. Solo ofrece los tipos de asiento del bus que
// tienen tarifa en el tramo.
func (r *Repositorio) Viajes(ctx context.Context, origen, destino string, desde, hasta time.Time) ([]dominio.Viaje, error) {
	viajes, err := r.viajes(ctx, &origen, &destino, desde, hasta)
	if err != nil {
		return nil, fmt.Errorf("buscar viajes de %s a %s: %w", origen, destino, err)
	}
	return viajes, nil
}

// ViajesDesde devuelve los viajes que salen del origen hacia cualquier ciudad con tarifa.
func (r *Repositorio) ViajesDesde(ctx context.Context, origen string, desde, hasta time.Time) ([]dominio.Viaje, error) {
	viajes, err := r.viajes(ctx, &origen, nil, desde, hasta)
	if err != nil {
		return nil, fmt.Errorf("buscar viajes desde %s: %w", origen, err)
	}
	return viajes, nil
}

// ViajesHacia devuelve los viajes que llegan al destino desde cualquier ciudad con tarifa.
func (r *Repositorio) ViajesHacia(ctx context.Context, destino string, desde, hasta time.Time) ([]dominio.Viaje, error) {
	viajes, err := r.viajes(ctx, nil, &destino, desde, hasta)
	if err != nil {
		return nil, fmt.Errorf("buscar viajes hacia %s: %w", destino, err)
	}
	return viajes, nil
}

func (r *Repositorio) viajes(ctx context.Context, origen, destino *string, desde, hasta time.Time) ([]dominio.Viaje, error) {
	filas, err := r.pool.Query(ctx, consultaViajes, origen, destino, desde, hasta)
	if err != nil {
		return nil, err
	}
	zona := dominio.ZonaLima()
	return pgx.CollectRows(filas, func(fila pgx.CollectableRow) (dominio.Viaje, error) {
		var (
			v       dominio.Viaje
			tipos   []string
			precios []int64
		)
		err := fila.Scan(&v.SalidaID,
			&v.Sube.Orden, &v.Sube.Ciudad, &v.Sube.Terminal, &v.Sube.Hora,
			&v.Baja.Orden, &v.Baja.Ciudad, &v.Baja.Terminal, &v.Baja.Hora,
			&tipos, &precios, &v.AsientosLibres)
		if err != nil {
			return dominio.Viaje{}, err
		}
		v.Sube.Hora, v.Baja.Hora = v.Sube.Hora.In(zona), v.Baja.Hora.In(zona)
		v.Servicios = make([]dominio.Servicio, len(tipos))
		for i := range tipos {
			v.Servicios[i] = dominio.Servicio{TipoAsiento: tipos[i], PrecioCentimos: precios[i]}
		}
		return v, nil
	})
}

// Ciudades devuelve cada ciudad con al menos una terminal, una sola vez y en orden alfabético.
func (r *Repositorio) Ciudades(ctx context.Context) ([]string, error) {
	filas, err := r.pool.Query(ctx, "SELECT DISTINCT ciudad FROM terminales ORDER BY ciudad")
	if err != nil {
		return nil, fmt.Errorf("leer las ciudades: %w", err)
	}
	return pgx.CollectRows(filas, pgx.RowTo[string])
}
