// Package postgres guarda en PostgreSQL las cajas de los agentes y sus cierres.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/caja/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/caja/dominio"
)

const (
	codigoRepetido      = "23505"
	codigoSinReferencia = "23503"
)

var _ aplicacion.Cajas = (*Repositorio)(nil)

type Repositorio struct {
	pool *pgxpool.Pool
}

func NuevoRepositorio(pool *pgxpool.Pool) *Repositorio {
	return &Repositorio{pool: pool}
}

func (r *Repositorio) Lugares(ctx context.Context) ([]dominio.Lugar, error) {
	filas, err := r.pool.Query(ctx, "SELECT id, nombre, ciudad FROM terminales ORDER BY ciudad, nombre")
	if err != nil {
		return nil, fmt.Errorf("leer las terminales: %w", err)
	}
	lugares, err := pgx.CollectRows(filas, pgx.RowToStructByPos[dominio.Lugar])
	if err != nil {
		return nil, fmt.Errorf("leer las terminales: %w", err)
	}
	return lugares, nil
}

func (r *Repositorio) Abrir(ctx context.Context, agente string, terminalID, inicialCentimos int64, ahora time.Time) error {
	_, err := r.pool.Exec(ctx, "INSERT INTO cajas (agente, terminal_id, inicial_centimos, abierta_en) VALUES ($1, $2, $3, $4)",
		agente, terminalID, inicialCentimos, ahora)
	var errPG *pgconn.PgError
	switch {
	case errors.As(err, &errPG) && errPG.Code == codigoRepetido:
		return dominio.ErrCajaAbierta
	case errors.As(err, &errPG) && errPG.Code == codigoSinReferencia:
		return dominio.ErrTerminalNoExiste
	case err != nil:
		return fmt.Errorf("abrir la caja: %w", err)
	}
	return nil
}

type consultor interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (r *Repositorio) Abierta(ctx context.Context, agente string) (dominio.Caja, error) {
	caja, err := leerAbierta(ctx, r.pool, agente, "")
	if err != nil {
		return dominio.Caja{}, fmt.Errorf("leer la caja: %w", err)
	}
	return caja, nil
}

// Cerrar toma la fila de la caja hasta terminar. Una venta en marcha la comparte, así el cierre la
// espera, y una venta que llega después ya encuentra la caja cerrada.
func (r *Repositorio) Cerrar(ctx context.Context, agente string, cerrar func(dominio.Caja) (dominio.Cierre, error)) (dominio.Cierre, error) {
	var cierre dominio.Cierre
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		caja, err := leerAbierta(ctx, tx, agente, " FOR UPDATE OF c")
		if err != nil {
			return err
		}
		if cierre, err = cerrar(caja); err != nil {
			return err
		}
		for _, cuenta := range cierre.Cuentas {
			_, err := tx.Exec(ctx, `INSERT INTO arqueos (caja_id, medio, vendido_centimos, devuelto_centimos, contado_centimos)
				VALUES ($1, $2, $3, $4, $5)`, caja.ID, cuenta.Medio, cuenta.VendidoCentimos, cuenta.DevueltoCentimos, cuenta.ContadoCentimos)
			if err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, "UPDATE cajas SET cerrada_en = $2 WHERE id = $1", caja.ID, cierre.CerradaEn)
		return err
	})
	if err != nil {
		return dominio.Cierre{}, fmt.Errorf("cerrar la caja: %w", err)
	}
	return cierre, nil
}

// Las ventas se leen después de tomar la caja, en otra consulta, para que el cierre vea también la
// que acaba de terminar mientras esperaba.
func leerAbierta(ctx context.Context, db consultor, agente, bloqueo string) (dominio.Caja, error) {
	caja := dominio.Caja{Agente: agente}
	err := db.QueryRow(ctx, `SELECT c.id, t.id, t.nombre, t.ciudad, c.inicial_centimos, c.abierta_en
		FROM cajas c JOIN terminales t ON t.id = c.terminal_id WHERE c.agente = $1 AND c.cerrada_en IS NULL`+bloqueo, agente).
		Scan(&caja.ID, &caja.Lugar.ID, &caja.Lugar.Nombre, &caja.Lugar.Ciudad, &caja.InicialCentimos, &caja.AbiertaEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Caja{}, dominio.ErrSinCaja
	}
	if err != nil {
		return dominio.Caja{}, err
	}
	filas, err := db.Query(ctx, `SELECT v.codigo, v.canal, p.medio, v.total_centimos::bigint, v.creado_en,
			EXISTS (SELECT 1 FROM anulaciones a WHERE a.venta_id = v.id)
		FROM ventas v JOIN pagos p ON p.id = v.pago_id WHERE v.caja_id = $1 ORDER BY v.creado_en DESC, v.id DESC`, caja.ID)
	if err != nil {
		return dominio.Caja{}, err
	}
	if caja.Ventas, err = pgx.CollectRows(filas, pgx.RowToStructByPos[dominio.Venta]); err != nil {
		return dominio.Caja{}, err
	}
	if caja.Enlaces, err = leerEnlaces(ctx, db, caja.ID); err != nil {
		return dominio.Caja{}, err
	}
	caja.Devoluciones, err = leerDevoluciones(ctx, db, caja.ID)
	return caja, err
}

// leerDevoluciones deja fuera las ventas de la misma caja: al anularse dejan de contar como vendidas,
// y descontarlas aquí las restaría dos veces.
func leerDevoluciones(ctx context.Context, db consultor, cajaID string) ([]dominio.Devolucion, error) {
	filas, err := db.Query(ctx, `SELECT v.codigo, d.monto_centimos::bigint, a.hecho_en
		FROM devoluciones_en_caja d JOIN anulaciones a ON a.venta_id = d.venta_id JOIN ventas v ON v.id = d.venta_id
		WHERE d.caja_id = $1 AND v.caja_id IS DISTINCT FROM d.caja_id ORDER BY a.hecho_en DESC, a.id DESC`, cajaID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, pgx.RowToStructByPos[dominio.Devolucion])
}

// leerEnlaces saca el secreto del titular de la compra, que existe mientras el enlace se puede pagar.
func leerEnlaces(ctx context.Context, db consultor, cajaID string) ([]dominio.Enlace, error) {
	filas, err := db.Query(ctx, `SELECT e.compra_id::text, e.monto_centimos::bigint, e.vence_en, COALESCE(v.codigo, ''),
			COALESCE(p.estado IN ('en_curso', 'en_revision'), false), COALESCE(split_part(c.titular, ':', 2), '')
		FROM enlaces_de_pago e
		LEFT JOIN compras c ON c.id = e.compra_id
		LEFT JOIN pagos p ON p.compra_id = e.compra_id AND p.estado IN ('en_curso', 'aprobado', 'en_revision')
		LEFT JOIN ventas v ON v.pago_id = p.id
		WHERE e.caja_id = $1 ORDER BY e.creado_en DESC`, cajaID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, pgx.RowToStructByPos[dominio.Enlace])
}
