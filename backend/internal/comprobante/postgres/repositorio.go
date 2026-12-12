// Package postgres guarda los comprobantes y reserva sus números en PostgreSQL.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/comprobante/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/comprobante/dominio"
	eventos "github.com/andr2116d/puriy/backend/internal/eventos/dominio"
	eventospostgres "github.com/andr2116d/puriy/backend/internal/eventos/postgres"
)

const temaVentas = "ventas"

type Repositorio struct {
	pool *pgxpool.Pool
}

func NuevoRepositorio(pool *pgxpool.Pool) *Repositorio {
	return &Repositorio{pool: pool}
}

// Venta lee la venta con las ciudades de su tramo y sus asientos en orden de número. El id se
// compara como texto, así un id que no es uuid da «no existe» y no un error de la base.
// Los asientos de una venta anulada están en asientos_anulados, y la nota de crédito los necesita.
func (r *Repositorio) Venta(ctx context.Context, ventaID string) (aplicacion.Venta, error) {
	venta := aplicacion.Venta{ID: ventaID}
	err := r.pool.QueryRow(ctx, `SELECT v.contacto, tor.ciudad, tde.ciudad
		FROM ventas v
		JOIN salidas s ON s.id = v.salida_id
		JOIN paradas por ON por.ruta_id = s.ruta_id AND por.orden = v.origen
		JOIN terminales tor ON tor.id = por.terminal_id
		JOIN paradas pde ON pde.ruta_id = s.ruta_id AND pde.orden = v.destino
		JOIN terminales tde ON tde.id = pde.terminal_id
		WHERE v.id::text = $1`, ventaID).Scan(&venta.Contacto, &venta.Origen, &venta.Destino)
	if errors.Is(err, pgx.ErrNoRows) {
		return aplicacion.Venta{}, aplicacion.ErrVentaNoExiste
	}
	if err != nil {
		return aplicacion.Venta{}, fmt.Errorf("leer la venta %s: %w", ventaID, err)
	}
	filas, err := r.pool.Query(ctx, `SELECT asiento, precio_centimos, datos FROM asientos_vendidos WHERE venta_id::text = $1
		UNION ALL
		SELECT asiento, precio_centimos, datos FROM asientos_anulados WHERE venta_id::text = $1
		ORDER BY asiento`, ventaID)
	if err != nil {
		return aplicacion.Venta{}, fmt.Errorf("leer los asientos de la venta %s: %w", ventaID, err)
	}
	venta.Asientos, err = pgx.CollectRows(filas, pgx.RowToStructByPos[aplicacion.Asiento])
	if err != nil {
		return aplicacion.Venta{}, fmt.Errorf("leer los asientos de la venta %s: %w", ventaID, err)
	}
	return venta, nil
}

// Reservar bloquea la venta, así dos entregas del mismo evento esperan una a la otra y la segunda
// encuentra el comprobante de la primera. Subir el contador de la serie bloquea su fila hasta el
// final de la transacción: varias Lambdas a la vez toman números seguidos, y si algo falla el
// número vuelve con el rollback, sin dejar un salto.
func (r *Repositorio) Reservar(ctx context.Context, ventaID string, tipo dominio.Tipo, serie string, ahora time.Time) (dominio.Comprobante, error) {
	var comprobante dominio.Comprobante
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var existe bool
		if err := tx.QueryRow(ctx, "SELECT true FROM ventas WHERE id::text = $1 FOR UPDATE", ventaID).Scan(&existe); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return aplicacion.ErrVentaNoExiste
			}
			return err
		}
		var err error
		comprobante, err = leer(ctx, tx, ventaID, tipo == dominio.NotaCredito)
		if !errors.Is(err, aplicacion.ErrSinComprobante) {
			return err
		}
		comprobante = dominio.Comprobante{VentaID: ventaID, Tipo: tipo, Serie: serie, Estado: dominio.EnEmision, Fecha: ahora}
		if err := tx.QueryRow(ctx, "UPDATE series SET ultimo = ultimo + 1 WHERE serie = $1 RETURNING ultimo", serie).Scan(&comprobante.Numero); err != nil {
			return fmt.Errorf("tomar el siguiente número de %s: %w", serie, err)
		}
		return tx.QueryRow(ctx, `INSERT INTO comprobantes (venta_id, tipo, serie, numero, creado_en)
			VALUES ($1, $2, $3, $4, $5) RETURNING id`, ventaID, tipo, serie, comprobante.Numero, ahora).Scan(&comprobante.ID)
	})
	if err != nil {
		return dominio.Comprobante{}, fmt.Errorf("reservar el comprobante de la venta %s: %w", ventaID, err)
	}
	return comprobante, nil
}

// Comprobante devuelve la boleta o la factura de la venta.
func (r *Repositorio) Comprobante(ctx context.Context, ventaID string) (dominio.Comprobante, error) {
	return leer(ctx, r.pool, ventaID, false)
}

// MarcarEmitido solo cambia un comprobante en emisión: uno emitido ya no cambia. En la misma
// transacción guarda ComprobanteEmitido, así el aviso sale una sola vez aunque se marque dos veces.
func (r *Repositorio) MarcarEmitido(ctx context.Context, id string, claves dominio.Claves, ahora time.Time) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var ventaID, tipo string
		err := tx.QueryRow(ctx, `UPDATE comprobantes SET estado = 'emitido', emitido_en = $2, pdf = $3, xml = $4, constancia = $5
			WHERE id = $1 AND estado = 'en_emision' RETURNING venta_id::text, tipo`,
			id, ahora, claves.PDF, claves.XML, claves.Constancia).Scan(&ventaID, &tipo)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		return avisarEmitido(ctx, tx, ventaID, tipo, claves.PDF)
	})
	if err != nil {
		return fmt.Errorf("marcar emitido el comprobante %s: %w", id, err)
	}
	return nil
}

// avisarEmitido guarda ComprobanteEmitido en el tema de ventas, con el mismo grupo que la venta, así
// llega en orden con BoletoGenerado al correo que manda los dos. No lleva datos de personas.
func avisarEmitido(ctx context.Context, tx pgx.Tx, ventaID, tipo, pdf string) error {
	datos, err := json.Marshal(struct {
		VentaID string `json:"ventaId"`
		Tipo    string `json:"tipo"`
		PDF     string `json:"pdf"`
	}{ventaID, tipo, pdf})
	if err != nil {
		return err
	}
	evento, err := eventos.Nuevo(temaVentas, "ComprobanteEmitido", ventaID, datos)
	if err != nil {
		return err
	}
	return eventospostgres.Guardar(ctx, tx, evento)
}

type consultor interface {
	QueryRow(ctx context.Context, sql string, argumentos ...any) pgx.Row
}

func leer(ctx context.Context, base consultor, ventaID string, nota bool) (dominio.Comprobante, error) {
	c := dominio.Comprobante{VentaID: ventaID}
	err := base.QueryRow(ctx, `SELECT id, tipo, serie, numero, estado, creado_en FROM comprobantes
		WHERE venta_id::text = $1 AND (tipo = 'nota_credito') = $2`, ventaID, nota).
		Scan(&c.ID, &c.Tipo, &c.Serie, &c.Numero, &c.Estado, &c.Fecha)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Comprobante{}, aplicacion.ErrSinComprobante
	}
	if err != nil {
		return dominio.Comprobante{}, fmt.Errorf("leer el comprobante de la venta %s: %w", ventaID, err)
	}
	c.Fecha = c.Fecha.UTC()
	return c, nil
}
