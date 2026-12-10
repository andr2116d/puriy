package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// detalle es la copia de lo que se cobra.
type detalle struct {
	Asientos []dominio.AsientoCobrado
	Contacto []byte
}

// asientosACobrar son los apartados de la compra con su precio y los datos de quien viaja.
const asientosACobrar = `
SELECT a.asiento, t.precio_centimos, p.huella, p.datos
FROM apartados a
JOIN salidas s ON s.id = a.salida_id
JOIN asientos b ON b.bus_id = s.bus_id AND b.numero = a.asiento
JOIN pisos pi ON pi.bus_id = b.bus_id AND pi.numero = b.piso
JOIN tarifas t ON t.salida_id = a.salida_id AND t.origen = a.origen AND t.destino = a.destino AND t.tipo_asiento = pi.tipo_asiento
LEFT JOIN pasajeros p ON p.compra_id = a.compra_id AND p.asiento = a.asiento
WHERE a.compra_id = $1
ORDER BY a.asiento`

func leerAsientos(ctx context.Context, db consultor, compraID string) ([]dominio.AsientoCobrado, int64, error) {
	filas, err := db.Query(ctx, asientosACobrar, compraID)
	if err != nil {
		return nil, 0, err
	}
	asientos, err := pgx.CollectRows(filas, pgx.RowToStructByPos[dominio.AsientoCobrado])
	var total int64
	for _, a := range asientos {
		total += a.PrecioCentimos
	}
	return asientos, total, err
}

// ultimoPago devuelve falso si la compra nunca tuvo un cobro de ese titular.
func ultimoPago(ctx context.Context, db consultor, compraID, titular string) (dominio.Pago, bool, error) {
	pago := dominio.Pago{CompraID: compraID, Titular: titular}
	var guardado []byte
	err := db.QueryRow(ctx, `SELECT p.id, p.salida_id, p.origen, p.destino, p.monto_centimos, p.estado, p.motivo, p.detalle, COALESCE(v.codigo, '')
		FROM pagos p LEFT JOIN ventas v ON v.pago_id = p.id
		WHERE p.compra_id::text = $1 AND p.titular = $2 ORDER BY p.creado_en DESC, p.id DESC LIMIT 1`, compraID, titular).
		Scan(&pago.ID, &pago.SalidaID, &pago.Tramo.Origen, &pago.Tramo.Destino, &pago.MontoCentimos, &pago.Estado, new(string), &guardado, &pago.Codigo)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Pago{}, false, nil
	}
	if err != nil {
		return dominio.Pago{}, false, err
	}
	var copia detalle
	if err := json.Unmarshal(guardado, &copia); err != nil {
		return dominio.Pago{}, false, err
	}
	pago.Asientos, pago.Contacto = copia.Asientos, copia.Contacto
	return pago, true, nil
}

// sinPagoEnMarcha falla si la compra se está cobrando o está en revisión: mientras tanto sus asientos
// y sus datos no cambian.
func sinPagoEnMarcha(ctx context.Context, tx pgx.Tx, compraID string) error {
	var hay bool
	err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pagos WHERE compra_id::text = $1 AND estado IN ('en_curso', 'en_revision'))", compraID).Scan(&hay)
	if err == nil && hay {
		return dominio.ErrPagoEnCurso
	}
	return err
}

func (r *Repositorio) Resumen(ctx context.Context, compraID, titular string, ahora time.Time) (dominio.Pago, error) {
	pago, hay, err := ultimoPago(ctx, r.pool, compraID, titular)
	if err != nil {
		return dominio.Pago{}, fmt.Errorf("leer el pago: %w", err)
	}
	if hay && pago.Estado != dominio.Rechazado {
		return pago, nil
	}
	compra, err := leerCompra(ctx, r.pool, compraID, titular, "")
	if err != nil {
		return dominio.Pago{}, fmt.Errorf("leer la compra a pagar: %w", err)
	}
	if !compra.Vigente(ahora) {
		return dominio.Pago{}, dominio.ErrCompraVencida
	}
	asientos, total, err := leerAsientos(ctx, r.pool, compraID)
	if err != nil {
		return dominio.Pago{}, fmt.Errorf("leer los asientos a pagar: %w", err)
	}
	return dominio.Pago{
		CompraID: compraID, Titular: titular, SalidaID: compra.SalidaID, Tramo: compra.Tramo,
		Asientos: asientos, MontoCentimos: total, Estado: dominio.PorPagar,
	}, nil
}

func (r *Repositorio) Iniciar(ctx context.Context, compraID, titular string, ahora time.Time) (dominio.Pago, bool, error) {
	var (
		pago  dominio.Pago
		nuevo bool
	)
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := bloquear(ctx, tx, "pago:"+compraID); err != nil {
			return err
		}
		anterior, hay, err := ultimoPago(ctx, tx, compraID, titular)
		if err != nil {
			return err
		}
		if hay && anterior.Estado != dominio.Rechazado {
			pago = anterior
			return nil
		}
		compra, err := leerCompra(ctx, tx, compraID, titular, " FOR UPDATE")
		if err != nil {
			return err
		}
		if !compra.Vigente(ahora) {
			return dominio.ErrCompraVencida
		}
		asientos, total, err := leerAsientos(ctx, tx, compraID)
		if err != nil {
			return err
		}
		var contacto []byte
		err = tx.QueryRow(ctx, "SELECT datos FROM contactos WHERE compra_id::text = $1", compraID).Scan(&contacto)
		if errors.Is(err, pgx.ErrNoRows) || len(asientos) != len(compra.Asientos) {
			return dominio.ErrFaltanDatos
		}
		if err != nil {
			return err
		}
		for _, a := range asientos {
			if a.Huella == nil {
				return dominio.ErrFaltanDatos
			}
		}
		copia, err := json.Marshal(detalle{Asientos: asientos, Contacto: contacto})
		if err != nil {
			return err
		}
		pago = dominio.Pago{
			CompraID: compraID, Titular: titular, SalidaID: compra.SalidaID, Tramo: compra.Tramo,
			Asientos: asientos, Contacto: contacto, MontoCentimos: total, Estado: dominio.EnCurso,
		}
		nuevo = true
		return tx.QueryRow(ctx, `INSERT INTO pagos (compra_id, titular, salida_id, origen, destino, monto_centimos, estado, detalle, creado_en)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
			compraID, titular, pago.SalidaID, pago.Tramo.Origen, pago.Tramo.Destino, total, pago.Estado, copia, ahora).Scan(&pago.ID)
	})
	if err != nil {
		return dominio.Pago{}, false, fmt.Errorf("iniciar el pago: %w", err)
	}
	return pago, nuevo, nil
}
