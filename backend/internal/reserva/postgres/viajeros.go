package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// GuardarViajeros reemplaza los datos de la compra en una sola transacción, así corregirlos no deja
// restos de lo anterior.
func (r *Repositorio) GuardarViajeros(ctx context.Context, compra dominio.Compra, protegidos aplicacion.ViajerosProtegidos, ahora time.Time) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		actual, err := leerCompra(ctx, tx, compra.ID, compra.Titular, " FOR UPDATE")
		if err != nil {
			return err
		}
		if !actual.Vigente(ahora) {
			return dominio.ErrCompraVencida
		}
		if err := sinPagoEnMarcha(ctx, tx, actual.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM pasajeros WHERE compra_id = $1", actual.ID); err != nil {
			return err
		}
		for _, p := range protegidos.Pasajeros {
			if err := guardarPasajero(ctx, tx, actual, p, ahora); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO contactos (compra_id, datos) VALUES ($1, $2)
			ON CONFLICT (compra_id) DO UPDATE SET datos = EXCLUDED.datos`, actual.ID, protegidos.Contacto)
		return err
	})
	if err != nil {
		return fmt.Errorf("guardar los pasajeros de la compra: %w", err)
	}
	return nil
}

func guardarPasajero(ctx context.Context, tx pgx.Tx, compra dominio.Compra, p aplicacion.PasajeroProtegido, ahora time.Time) error {
	// Una compra vencida que todavía no se limpió no debe impedir que la persona vuelva a comprar.
	err := liberar(ctx, tx, `DELETE FROM apartados a USING compras c, pasajeros p
		WHERE c.id = a.compra_id AND p.compra_id = a.compra_id AND p.asiento = a.asiento AND c.vence_en <= $5
		AND a.salida_id = $1 AND p.huella = $2 AND a.origen < $4 AND a.destino > $3
		RETURNING a.salida_id, a.asiento, a.origen, a.destino`,
		compra.SalidaID, p.Huella, compra.Tramo.Origen, compra.Tramo.Destino, ahora)
	if err != nil {
		return err
	}
	var vendida bool
	err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM asientos_vendidos
		WHERE salida_id = $1 AND huella = $2 AND origen < $4 AND destino > $3)`,
		compra.SalidaID, p.Huella, compra.Tramo.Origen, compra.Tramo.Destino).Scan(&vendida)
	if err != nil {
		return err
	}
	if vendida {
		return dominio.ErrDocumentoRepetido
	}
	_, err = tx.Exec(ctx, `INSERT INTO pasajeros (compra_id, salida_id, asiento, origen, destino, huella, datos)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		compra.ID, compra.SalidaID, p.Asiento, compra.Tramo.Origen, compra.Tramo.Destino, p.Huella, p.Datos)
	var errPG *pgconn.PgError
	if errors.As(err, &errPG) && errPG.Code == codigoExclusion {
		return dominio.ErrDocumentoRepetido
	}
	return err
}
