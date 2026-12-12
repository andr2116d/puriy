package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// Embarcar marca como embarcado el boleto de una venta y su asiento. Rechaza el que no existe, el de
// otra salida, el anulado y el que ya se usó. Marcarlo solo tiene efecto si aún no lo estaba: la
// clave primaria de embarques hace que, de dos escaneos a la vez, uno embarque y el otro espere y
// reciba «ya se usó». El asiento vendido se lee con FOR SHARE para que una anulación a la vez no lo
// libere en medio del embarque.
func (r *Repositorio) Embarcar(ctx context.Context, salidaID int64, ventaID string, asiento int, hechoPor string, ahora time.Time) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var id string
		var salidaDeLaVenta int64
		// El id se compara como texto, así uno que no es uuid da «no existe» y no un error de la base.
		err := tx.QueryRow(ctx, "SELECT id, salida_id FROM ventas WHERE id::text = $1", ventaID).Scan(&id, &salidaDeLaVenta)
		if errors.Is(err, pgx.ErrNoRows) {
			return dominio.ErrBoletoNoExiste
		}
		if err != nil {
			return err
		}
		if salidaDeLaVenta != salidaID {
			return dominio.ErrOtraSalida
		}
		// La salida se comparte con los demás embarques y se bloquea frente al cierre: un embarque
		// en curso termina antes de cerrar, y uno que llega después encuentra la salida cerrada.
		var cerrada bool
		err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM cierres_de_embarque WHERE salida_id = s.id)
			FROM salidas s WHERE s.id = $1 FOR SHARE OF s`, salidaID).Scan(&cerrada)
		if err != nil {
			return err
		}
		if cerrada {
			return dominio.ErrEmbarqueCerrado
		}
		var vendido int
		err = tx.QueryRow(ctx, "SELECT 1 FROM asientos_vendidos WHERE venta_id = $1 AND asiento = $2 FOR SHARE", id, asiento).Scan(&vendido)
		if errors.Is(err, pgx.ErrNoRows) {
			return motivoDeNoVendido(ctx, tx, id, asiento)
		}
		if err != nil {
			return err
		}
		marca, err := tx.Exec(ctx, `INSERT INTO embarques (venta_id, asiento, salida_id, embarcado_en, hecho_por)
			VALUES ($1, $2, $3, $4, $5) ON CONFLICT DO NOTHING`, id, asiento, salidaID, ahora, hechoPor)
		if err != nil {
			return err
		}
		if marca.RowsAffected() == 0 {
			return dominio.ErrBoletoYaUsado
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("embarcar el boleto: %w", err)
	}
	return nil
}

// motivoDeNoVendido dice por qué un asiento ya no figura vendido en la venta: o se anuló, o nunca fue de ella.
func motivoDeNoVendido(ctx context.Context, tx pgx.Tx, ventaID string, asiento int) error {
	var anulado bool
	err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM asientos_anulados WHERE venta_id = $1 AND asiento = $2)", ventaID, asiento).Scan(&anulado)
	if err != nil {
		return err
	}
	if anulado {
		return dominio.ErrBoletoAnulado
	}
	return dominio.ErrBoletoNoExiste
}

// Abordo dice si algún pasajero de la venta ya embarcó.
func (r *Repositorio) Abordo(ctx context.Context, ventaID string) (bool, error) {
	var abordo bool
	// El id se compara como texto: uno que no es uuid da «nadie a bordo» y no un error de la base.
	err := r.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM embarques WHERE venta_id::text = $1)", ventaID).Scan(&abordo)
	if err != nil {
		return false, fmt.Errorf("leer los embarques de la venta: %w", err)
	}
	return abordo, nil
}

// Embarcados lista a quienes ya subieron a la salida, en orden de asiento, con su tramo. Un asiento
// con embarque no se puede anular, así que sigue figurando vendido y sus datos siempre se leen.
func (r *Repositorio) Embarcados(ctx context.Context, salidaID int64) ([]dominio.Embarcado, error) {
	filas, err := r.pool.Query(ctx, `SELECT av.asiento, av.datos, tor.ciudad, tde.ciudad
		FROM embarques e
		JOIN asientos_vendidos av ON av.venta_id = e.venta_id AND av.asiento = e.asiento
		JOIN salidas s ON s.id = e.salida_id
		JOIN paradas por ON por.ruta_id = s.ruta_id AND por.orden = av.origen
		JOIN terminales tor ON tor.id = por.terminal_id
		JOIN paradas pde ON pde.ruta_id = s.ruta_id AND pde.orden = av.destino
		JOIN terminales tde ON tde.id = pde.terminal_id
		WHERE e.salida_id = $1
		ORDER BY av.asiento`, salidaID)
	if err != nil {
		return nil, fmt.Errorf("leer los embarcados de la salida %d: %w", salidaID, err)
	}
	embarcados, err := pgx.CollectRows(filas, pgx.RowToStructByPos[dominio.Embarcado])
	if err != nil {
		return nil, fmt.Errorf("leer los embarcados de la salida %d: %w", salidaID, err)
	}
	return embarcados, nil
}
