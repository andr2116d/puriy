package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

// Una fila por cada tipo de asiento del bus con tarifa en el tramo. Los asientos libres de un tipo
// son los de sus pisos que no tienen una venta que se cruce con el tramo.
const consultaDetalle = `
WITH ` + horas + `,
tramo AS (
	SELECT s.id AS salida_id, s.bus_id, o.orden AS sube, d.orden AS baja, o.ciudad AS ciudad_sube,
		d.ciudad AS ciudad_baja,
		s.sale_en + make_interval(mins => o.minutos::int) AS sube_en,
		s.sale_en + make_interval(mins => d.minutos::int) AS baja_en,
		COALESCE(ro.terminal_id, o.terminal_id) AS terminal_sube,
		COALESCE(rd.terminal_id, d.terminal_id) AS terminal_baja
	FROM salidas s
	JOIN horas o ON o.ruta_id = s.ruta_id AND o.orden = $2
	JOIN horas d ON d.ruta_id = s.ruta_id AND d.orden = $3 AND d.orden > o.orden
	LEFT JOIN terminales_de_salida ro ON ro.salida_id = s.id AND ro.orden = o.orden
	LEFT JOIN terminales_de_salida rd ON rd.salida_id = s.id AND rd.orden = d.orden
	WHERE s.id = $1 AND NOT s.cancelada
)
SELECT t.sube, t.ciudad_sube, ts.nombre, t.sube_en, t.baja, t.ciudad_baja, td.nombre, t.baja_en,
	b.comodidades, f.tipo_asiento, f.precio_centimos,
	ARRAY(SELECT pi.numero::int FROM pisos pi
		WHERE pi.bus_id = t.bus_id AND pi.tipo_asiento = f.tipo_asiento ORDER BY pi.numero),
	(SELECT count(*) FROM asientos a
		JOIN pisos pi ON pi.bus_id = a.bus_id AND pi.numero = a.piso
		WHERE a.bus_id = t.bus_id AND pi.tipo_asiento = f.tipo_asiento
			AND NOT EXISTS (SELECT 1 FROM asientos_vendidos v
				WHERE v.salida_id = t.salida_id AND v.asiento = a.numero AND v.origen < t.baja AND v.destino > t.sube))
FROM tramo t
JOIN buses b ON b.id = t.bus_id
JOIN terminales ts ON ts.id = t.terminal_sube
JOIN terminales td ON td.id = t.terminal_baja
JOIN tarifas f ON f.salida_id = t.salida_id AND f.origen = t.sube AND f.destino = t.baja
	AND EXISTS (SELECT 1 FROM pisos pi WHERE pi.bus_id = t.bus_id AND pi.tipo_asiento = f.tipo_asiento)
ORDER BY f.precio_centimos, f.tipo_asiento`

// Detalle lee de la base, sin caché, cada servicio de la salida en el tramo de la parada sube a la
// parada baja, con su precio y los asientos que le quedan. Si la salida no existe, está cancelada o
// no vende ese tramo, devuelve dominio.ErrViajeNoEncontrado.
func (r *Repositorio) Detalle(ctx context.Context, salidaID int64, sube, baja int) (dominio.DetalleViaje, error) {
	filas, err := r.pool.Query(ctx, consultaDetalle, salidaID, sube, baja)
	if err != nil {
		return dominio.DetalleViaje{}, fmt.Errorf("leer el detalle de la salida %d: %w", salidaID, err)
	}
	detalle := dominio.DetalleViaje{SalidaID: salidaID}
	var servicio dominio.ServicioDelViaje
	_, err = pgx.ForEachRow(filas, []any{
		&detalle.Sube.Orden, &detalle.Sube.Ciudad, &detalle.Sube.Terminal, &detalle.Sube.Hora,
		&detalle.Baja.Orden, &detalle.Baja.Ciudad, &detalle.Baja.Terminal, &detalle.Baja.Hora,
		&detalle.Comodidades, &servicio.TipoAsiento, &servicio.PrecioCentimos, &servicio.Pisos, &servicio.AsientosLibres,
	}, func() error {
		detalle.Servicios = append(detalle.Servicios, servicio)
		servicio = dominio.ServicioDelViaje{}
		return nil
	})
	if err != nil {
		return dominio.DetalleViaje{}, fmt.Errorf("leer el detalle de la salida %d: %w", salidaID, err)
	}
	if len(detalle.Servicios) == 0 {
		return dominio.DetalleViaje{}, fmt.Errorf("salida %d del tramo %d a %d: %w", salidaID, sube, baja, dominio.ErrViajeNoEncontrado)
	}
	zona := dominio.ZonaLima()
	detalle.Sube.Hora, detalle.Baja.Hora = detalle.Sube.Hora.In(zona), detalle.Baja.Hora.In(zona)
	return detalle, nil
}
