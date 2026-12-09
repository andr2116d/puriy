package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/eventos/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/eventos/dominio"
)

// candadoPublicacion identifica el candado de PostgreSQL que deja publicar a un solo trabajador a
// la vez. Con dos publicando, un evento de una compra podría salir antes que el anterior.
const candadoPublicacion int64 = 7_310_001

// Bandeja entrega los eventos pendientes al trabajador que los publica.
type Bandeja struct {
	pool *pgxpool.Pool
}

var _ aplicacion.Bandeja = (*Bandeja)(nil)

// NuevaBandeja usa el pool para tomar y marcar los eventos.
func NuevaBandeja(pool *pgxpool.Pool) *Bandeja {
	return &Bandeja{pool: pool}
}

// Tomar abre una transacción con el candado de publicación y devuelve los pendientes más antiguos.
// Si otro trabajador tiene el candado, devuelve un lote vacío sin esperar.
func (b *Bandeja) Tomar(ctx context.Context, maximo int) (aplicacion.Lote, error) {
	tx, err := b.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("abrir la transacción de publicación: %w", err)
	}
	var conCandado bool
	if err := tx.QueryRow(ctx, "SELECT pg_try_advisory_xact_lock($1)", candadoPublicacion).Scan(&conCandado); err != nil {
		deshacer(ctx, tx)
		return nil, fmt.Errorf("pedir el candado de publicación: %w", err)
	}
	if !conCandado {
		deshacer(ctx, tx)
		return &lote{}, nil
	}
	eventos, err := pendientes(ctx, tx, maximo)
	if err != nil {
		deshacer(ctx, tx)
		return nil, err
	}
	return &lote{tx: tx, eventos: eventos}, nil
}

func pendientes(ctx context.Context, tx pgx.Tx, maximo int) ([]dominio.Guardado, error) {
	filas, err := tx.Query(ctx,
		"SELECT id::text, tema, tipo, grupo, datos FROM eventos WHERE publicado_en IS NULL ORDER BY orden LIMIT $1",
		maximo,
	)
	if err != nil {
		return nil, fmt.Errorf("leer los eventos pendientes: %w", err)
	}
	defer filas.Close()
	var eventos []dominio.Guardado
	for filas.Next() {
		var id, tema, tipo, grupo string
		var datos []byte
		if err := filas.Scan(&id, &tema, &tipo, &grupo, &datos); err != nil {
			return nil, fmt.Errorf("leer un evento pendiente: %w", err)
		}
		evento, err := dominio.Nuevo(tema, tipo, grupo, datos)
		if err != nil {
			return nil, fmt.Errorf("leer el evento %s: %w", id, err)
		}
		eventos = append(eventos, dominio.Guardado{ID: id, Evento: evento})
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("leer los eventos pendientes: %w", err)
	}
	return eventos, nil
}

type lote struct {
	tx      pgx.Tx
	eventos []dominio.Guardado
}

func (l *lote) Eventos() []dominio.Guardado {
	return append([]dominio.Guardado(nil), l.eventos...)
}

func (l *lote) Confirmar(ctx context.Context, publicados int) error {
	if l.tx == nil {
		return nil
	}
	if publicados > 0 {
		ids := make([]string, 0, publicados)
		for _, evento := range l.eventos[:publicados] {
			ids = append(ids, evento.ID)
		}
		if _, err := l.tx.Exec(ctx, "UPDATE eventos SET publicado_en = now() WHERE id = ANY($1::uuid[])", ids); err != nil {
			return fmt.Errorf("marcar los eventos publicados: %w", err)
		}
	}
	if err := l.tx.Commit(ctx); err != nil {
		return fmt.Errorf("confirmar la publicación: %w", err)
	}
	return nil
}

func (l *lote) Soltar(ctx context.Context) {
	if l.tx != nil {
		deshacer(ctx, l.tx)
	}
}

// deshacer cierra la transacción aunque el contexto ya esté cancelado, así el candado y la conexión
// vuelven al pool. Después de Commit no hace nada. Si falla, pgx cierra la conexión, que también
// suelta el candado; solo queda avisarlo.
func deshacer(ctx context.Context, tx pgx.Tx) {
	if err := tx.Rollback(context.WithoutCancel(ctx)); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		slog.WarnContext(ctx, "no se pudo deshacer la transacción de publicación", "error", err)
	}
}
