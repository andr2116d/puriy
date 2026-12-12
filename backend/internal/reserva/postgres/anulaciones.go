package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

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

// Anular guarda la anulación, libera los asientos y deja VentaAnulada en una sola transacción: nunca
// queda una venta anulada con sus asientos aún ocupados. La anulación va primero: su clave única
// hace esperar a quien anule a la vez, y esa segunda anulación falla sin tocar nada más. Devuelve el
// cargo que hay que devolver, vacío si se pagó en efectivo.
func (r *Repositorio) Anular(ctx context.Context, ventaID, motivo, hechoPor string, ahora time.Time) (string, error) {
	var cargo string
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var id string
		// El id se compara como texto, así uno que no es uuid da «no existe» y no un error de la base.
		err := tx.QueryRow(ctx, `SELECT v.id, p.cargo_id FROM ventas v JOIN pagos p ON p.id = v.pago_id
			WHERE v.id::text = $1`, ventaID).Scan(&id, &cargo)
		if errors.Is(err, pgx.ErrNoRows) {
			return dominio.ErrVentaNoExiste
		}
		if err != nil {
			return err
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
		if err := liberar(ctx, tx, pasarAAnulados, id); err != nil {
			return err
		}
		return avisarAnulacion(ctx, tx, id, motivo)
	})
	if err != nil {
		return "", fmt.Errorf("anular la venta: %w", err)
	}
	return cargo, nil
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
