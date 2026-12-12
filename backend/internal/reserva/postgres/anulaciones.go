package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	eventos "github.com/andr2116d/puriy/backend/internal/eventos/dominio"
	eventospostgres "github.com/andr2116d/puriy/backend/internal/eventos/postgres"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// pasarAAnulados borra los asientos vendidos de la venta, guarda su copia para la nota de crédito y
// devuelve cada uno para avisar que quedó libre.
const pasarAAnulados = `
WITH vendidos AS (
	DELETE FROM asientos_vendidos WHERE venta_id = $1
	RETURNING venta_id, salida_id, asiento, origen, destino, precio_centimos, huella, datos
), copia AS (
	INSERT INTO asientos_anulados (venta_id, salida_id, asiento, origen, destino, precio_centimos, huella, datos)
	SELECT venta_id, salida_id, asiento, origen, destino, precio_centimos, huella, datos FROM vendidos
)
SELECT salida_id, asiento, origen, destino FROM vendidos`

// porAnular lee la venta con su viaje y, si ya se anuló, con su registro. Los asientos de una venta
// anulada salen de su copia, y la hora es la que el bus pasa por donde sube el pasajero.
const porAnular = `
SELECT v.id, v.codigo, o.ciudad, d.ciudad,
	s.sale_en + make_interval(mins => (
		SELECT sum(p.minutos_desde_anterior) FROM paradas p WHERE p.ruta_id = s.ruta_id AND p.orden <= v.origen)::int),
	ARRAY(SELECT asiento FROM asientos_vendidos WHERE venta_id = v.id
		UNION SELECT asiento FROM asientos_anulados WHERE venta_id = v.id ORDER BY 1)::int[],
	v.total_centimos::bigint, v.creado_en, v.canal, p.medio, COALESCE(t.nombre, ''),
	EXISTS (SELECT 1 FROM embarques e WHERE e.venta_id = v.id),
	a.motivo, a.hecho_en, p.estado = 'devuelto'
FROM ventas v
JOIN pagos p ON p.id = v.pago_id
JOIN salidas s ON s.id = v.salida_id
JOIN paradas po ON po.ruta_id = s.ruta_id AND po.orden = v.origen
JOIN terminales o ON o.id = po.terminal_id
JOIN paradas pd ON pd.ruta_id = s.ruta_id AND pd.orden = v.destino
JOIN terminales d ON d.id = pd.terminal_id
LEFT JOIN cajas c ON c.id = v.caja_id
LEFT JOIN terminales t ON t.id = c.terminal_id
LEFT JOIN anulaciones a ON a.venta_id = v.id
WHERE v.codigo = $1`

func (r *Repositorio) PorAnular(ctx context.Context, codigo string) (dominio.VentaPorAnular, error) {
	var (
		venta    dominio.VentaPorAnular
		motivo   *string
		hechaEn  *time.Time
		devuelto bool
	)
	err := r.pool.QueryRow(ctx, porAnular, codigo).Scan(&venta.ID, &venta.Codigo, &venta.Origen, &venta.Destino, &venta.SaleEn, &venta.Asientos,
		&venta.TotalCentimos, &venta.VendidaEn, &venta.Canal, &venta.Medio, &venta.Terminal, &venta.Embarcada, &motivo, &hechaEn, &devuelto)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.VentaPorAnular{}, dominio.ErrVentaNoExiste
	}
	if err != nil {
		return dominio.VentaPorAnular{}, fmt.Errorf("leer la venta %s: %w", codigo, err)
	}
	if motivo != nil && hechaEn != nil {
		venta.Anulacion = &dominio.Anulacion{Motivo: *motivo, HechaEn: *hechaEn, Devolucion: dominio.DevolucionDe(venta.Medio, devuelto)}
	}
	return venta, nil
}

// Anular guarda la anulación, libera los asientos, saca el efectivo de una caja y deja VentaAnulada en
// una sola transacción: nunca queda una venta anulada con sus asientos aún ocupados ni con su efectivo
// sin devolver. La clave única de la anulación hace esperar a quien anule a la vez, y esa segunda
// anulación falla sin tocar nada más.
func (r *Repositorio) Anular(ctx context.Context, ventaID, motivo, hechoPor string, ahora time.Time) (dominio.VentaAnulada, error) {
	var anulada dominio.VentaAnulada
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var (
			id     string
			pagoID string
		)
		// El id se compara como texto, así uno que no es uuid da «no existe» y no un error de la base.
		err := tx.QueryRow(ctx, `SELECT v.id, v.titular, p.id, p.medio, p.cargo_id FROM ventas v JOIN pagos p ON p.id = v.pago_id
			WHERE v.id::text = $1`, ventaID).Scan(&id, &anulada.Titular, &pagoID, &anulada.Medio, &anulada.CargoID)
		if errors.Is(err, pgx.ErrNoRows) {
			return dominio.ErrVentaNoExiste
		}
		if err != nil {
			return err
		}
		enEfectivo := anulada.Medio == caja.Efectivo
		// Una venta toma su caja antes que sus asientos. Aquí se sigue el mismo orden, para que una venta y
		// una anulación a la vez no se queden esperando la una a la otra.
		if enEfectivo {
			if err := tomarCajas(ctx, tx, id); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, "INSERT INTO anulaciones (venta_id, motivo, hecho_por, hecho_en) VALUES ($1, $2, $3, $4)",
			id, motivo, hechoPor, ahora)
		var errPG *pgconn.PgError
		if errors.As(err, &errPG) && errPG.Code == codigoRepetido {
			return dominio.ErrVentaAnulada
		}
		if err != nil {
			return err
		}
		// Los asientos se bloquean antes de mirar si alguien subió: así un embarque en curso termina
		// primero y se ve, y uno que llega después espera a esta transacción y encuentra el boleto anulado.
		if _, err := tx.Exec(ctx, "SELECT 1 FROM asientos_vendidos WHERE venta_id = $1 FOR UPDATE", id); err != nil {
			return err
		}
		var abordo bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM embarques WHERE venta_id = $1)", id).Scan(&abordo); err != nil {
			return err
		}
		if abordo {
			return dominio.ErrYaEmbarco
		}
		if enEfectivo {
			if err := devolverEnCaja(ctx, tx, id, pagoID); err != nil {
				return err
			}
		}
		if err := liberar(ctx, tx, pasarAAnulados, id); err != nil {
			return err
		}
		return avisarAnulacion(ctx, tx, id, motivo)
	})
	if err != nil {
		return dominio.VentaAnulada{}, fmt.Errorf("anular la venta: %w", err)
	}
	return anulada, nil
}

// tomarCajas detiene las ventas y el cierre de las cajas abiertas de la terminal hasta terminar, para
// que el efectivo no cambie mientras se elige de cuál sale. Van siempre en el mismo orden.
func tomarCajas(ctx context.Context, tx pgx.Tx, ventaID string) error {
	_, err := tx.Exec(ctx, `SELECT 1 FROM cajas WHERE cerrada_en IS NULL AND terminal_id = (
			SELECT c.terminal_id FROM ventas v JOIN cajas c ON c.id = v.caja_id WHERE v.id = $1)
		ORDER BY id FOR NO KEY UPDATE`, ventaID)
	return err
}

// elegirCaja busca la caja que devuelve el efectivo. Si la que vendió sigue abierta sale de ella, que
// con la venta ya anulada dejó de contarla. Si ya cerró, sale de la última que se abrió en la misma
// terminal y alcanza para pagarlo.
const elegirCaja = `
WITH venta AS (
	SELECT v.caja_id, v.total_centimos, c.terminal_id, c.cerrada_en IS NULL AS abierta
	FROM ventas v JOIN cajas c ON c.id = v.caja_id WHERE v.id = $1
)
SELECT c.id, venta.total_centimos
FROM venta JOIN cajas c ON c.terminal_id = venta.terminal_id AND c.cerrada_en IS NULL
WHERE (NOT venta.abierta OR c.id = venta.caja_id)
	AND c.inicial_centimos + COALESCE((
			SELECT sum(v.total_centimos) FROM ventas v JOIN pagos p ON p.id = v.pago_id
			WHERE v.caja_id = c.id AND p.medio = 'efectivo' AND NOT EXISTS (SELECT 1 FROM anulaciones a WHERE a.venta_id = v.id)), 0)
		- COALESCE((
			SELECT sum(d.monto_centimos) FROM devoluciones_en_caja d JOIN ventas v ON v.id = d.venta_id
			WHERE d.caja_id = c.id AND v.caja_id <> c.id), 0)
		>= CASE WHEN venta.abierta THEN 0 ELSE venta.total_centimos END
ORDER BY c.abierta_en DESC, c.id
LIMIT 1`

// devolverEnCaja saca el efectivo de una caja y deja el pago devuelto.
func devolverEnCaja(ctx context.Context, tx pgx.Tx, ventaID, pagoID string) error {
	var (
		cajaID string
		monto  int64
	)
	err := tx.QueryRow(ctx, elegirCaja, ventaID).Scan(&cajaID, &monto)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.ErrSinEfectivo
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "INSERT INTO devoluciones_en_caja (venta_id, caja_id, monto_centimos) VALUES ($1, $2, $3)", ventaID, cajaID, monto); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "UPDATE pagos SET estado = $2 WHERE id = $1", pagoID, dominio.Devuelto)
	return err
}

// Devuelta anota que el dinero volvió al pasajero. Solo cambia el pago de una venta anulada: hasta
// entonces el pago sigue aprobado, y eso es lo que la conciliación reintenta.
func (r *Repositorio) Devuelta(ctx context.Context, ventaID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE pagos SET estado = $2
		WHERE estado = 'aprobado' AND id = (
			SELECT v.pago_id FROM ventas v JOIN anulaciones a ON a.venta_id = v.id WHERE v.id::text = $1)`,
		ventaID, dominio.Devuelto)
	return err
}

// avisarAnulacion guarda VentaAnulada con el motivo, que es lo que lee la nota de crédito. No lleva
// datos de personas.
func avisarAnulacion(ctx context.Context, tx pgx.Tx, ventaID, motivo string) error {
	datos, err := json.Marshal(struct {
		VentaID string `json:"ventaId"`
		Motivo  string `json:"motivo"`
	}{ventaID, motivo})
	if err != nil {
		return err
	}
	evento, err := eventos.Nuevo(temaVentas, "VentaAnulada", ventaID, datos)
	if err != nil {
		return err
	}
	return eventospostgres.Guardar(ctx, tx, evento)
}

// DevolucionesPendientes lee las anulaciones pagadas con tarjeta cuyo pago sigue aprobado: la venta
// se anuló pero la pasarela no confirmó la devolución.
func (r *Repositorio) DevolucionesPendientes(ctx context.Context) ([]dominio.CobroPorDevolver, error) {
	filas, err := r.pool.Query(ctx, `SELECT v.id::text, p.cargo_id
		FROM anulaciones a
		JOIN ventas v ON v.id = a.venta_id
		JOIN pagos p ON p.id = v.pago_id
		WHERE p.estado = 'aprobado' AND p.cargo_id <> ''
		ORDER BY a.hecho_en, a.id`)
	if err != nil {
		return nil, fmt.Errorf("leer las devoluciones pendientes: %w", err)
	}
	pendientes, err := pgx.CollectRows(filas, pgx.RowToStructByPos[dominio.CobroPorDevolver])
	if err != nil {
		return nil, fmt.Errorf("leer las devoluciones pendientes: %w", err)
	}
	return pendientes, nil
}
