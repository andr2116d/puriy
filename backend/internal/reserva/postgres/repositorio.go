// Package postgres guarda en PostgreSQL las compras y sus asientos apartados.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	programacion "github.com/andr2116d/puriy/backend/internal/programacion/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

const codigoExclusion = "23P01"

type Repositorio struct {
	pool *pgxpool.Pool
}

func NuevoRepositorio(pool *pgxpool.Pool) *Repositorio {
	return &Repositorio{pool: pool}
}

// Un asiento está ocupado en el tramo si su venta o su apartado se cruzan con él. Un apartado vencido
// no cuenta, aunque todavía no se haya borrado.
const consultaMapa = `
WITH viaje AS (
	SELECT s.id, s.bus_id, s.sale_en + make_interval(mins => (
		SELECT sum(minutos_desde_anterior) FROM paradas p WHERE p.ruta_id = s.ruta_id AND p.orden <= $2)::int) AS pasa_en
	FROM salidas s
	WHERE s.id = $1 AND NOT s.cancelada
		AND EXISTS (SELECT 1 FROM paradas p WHERE p.ruta_id = s.ruta_id AND p.orden = $3)
)
SELECT v.pasa_en, a.numero, a.piso, a.fila, a.columna, pi.tipo_asiento, a.preferencial, t.precio_centimos,
	EXISTS (SELECT 1 FROM asientos_vendidos x
		WHERE x.salida_id = v.id AND x.asiento = a.numero AND x.origen < $3 AND x.destino > $2),
	COALESCE((SELECT ap.compra_id::text FROM apartados ap JOIN compras c ON c.id = ap.compra_id
		WHERE ap.salida_id = v.id AND ap.asiento = a.numero AND ap.origen < $3 AND ap.destino > $2 AND c.vence_en > $5
		ORDER BY ap.compra_id::text = $4 DESC LIMIT 1), '')
FROM viaje v
JOIN asientos a ON a.bus_id = v.bus_id
JOIN pisos pi ON pi.bus_id = a.bus_id AND pi.numero = a.piso
JOIN tarifas t ON t.salida_id = v.id AND t.origen = $2 AND t.destino = $3 AND t.tipo_asiento = pi.tipo_asiento
ORDER BY a.numero`

func (r *Repositorio) Mapa(ctx context.Context, salidaID int64, tramo programacion.Tramo, compraID string, ahora time.Time) (dominio.Mapa, error) {
	mapa := dominio.Mapa{SalidaID: salidaID, Tramo: tramo}
	filas, err := r.pool.Query(ctx, consultaMapa, salidaID, tramo.Origen, tramo.Destino, compraID, ahora)
	if err != nil {
		return dominio.Mapa{}, fmt.Errorf("leer el mapa de la salida %d: %w", salidaID, err)
	}
	mapa.Asientos, err = pgx.CollectRows(filas, func(fila pgx.CollectableRow) (dominio.AsientoDelMapa, error) {
		var (
			a           dominio.AsientoDelMapa
			vendido     bool
			apartadoPor string
		)
		err := fila.Scan(&mapa.PasaPorElOrigen, &a.Numero, &a.Piso, &a.Fila, &a.Columna, &a.TipoAsiento,
			&a.Preferencial, &a.PrecioCentimos, &vendido, &apartadoPor)
		a.Estado = dominio.EstadoDe(vendido, apartadoPor, compraID)
		return a, err
	})
	if err != nil {
		return dominio.Mapa{}, fmt.Errorf("leer el mapa de la salida %d: %w", salidaID, err)
	}
	if len(mapa.Asientos) == 0 {
		return dominio.Mapa{}, dominio.ErrViajeNoDisponible
	}
	return mapa, nil
}

// Apartar bloquea en la base, en este orden, al titular que empieza una compra o la compra que
// continúa, y después el asiento, así dos pedidos a la vez no se saltan las reglas.
func (r *Repositorio) Apartar(ctx context.Context, pedido aplicacion.Pedido, asiento dominio.AsientoDelBus, ahora time.Time) (dominio.Compra, error) {
	var compra dominio.Compra
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var err error
		if compra, err = abrirCompra(ctx, tx, pedido, ahora); err != nil {
			return err
		}
		yaEstaba, err := compra.Revisar(asiento, pedido.NecesitaPreferencial, ahora)
		if err != nil || yaEstaba {
			return err
		}
		if err := guardarApartado(ctx, tx, compra, asiento.Numero, pedido.NecesitaPreferencial, ahora); err != nil {
			return err
		}
		compra.Asientos = append(compra.Asientos, dominio.Apartado{Asiento: asiento.Numero, NecesitaPreferencial: pedido.NecesitaPreferencial})
		return nil
	})
	if err != nil {
		return dominio.Compra{}, fmt.Errorf("apartar el asiento %d de la salida %d: %w", asiento.Numero, pedido.SalidaID, err)
	}
	return compra, nil
}

func abrirCompra(ctx context.Context, tx pgx.Tx, pedido aplicacion.Pedido, ahora time.Time) (dominio.Compra, error) {
	if pedido.CompraID != "" {
		compra, err := leerCompra(ctx, tx, pedido.CompraID, pedido.Titular, " FOR UPDATE")
		if err == nil {
			err = sinPagoEnMarcha(ctx, tx, compra.ID)
		}
		if err == nil && (compra.SalidaID != pedido.SalidaID || compra.Tramo != pedido.Tramo) {
			err = dominio.ErrCompraDeOtroViaje
		}
		return compra, err
	}
	if err := bloquear(ctx, tx, "titular:"+pedido.Titular); err != nil {
		return dominio.Compra{}, err
	}
	var enCurso int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM compras c WHERE c.titular = $1 AND c.vence_en > $2
		AND EXISTS (SELECT 1 FROM apartados a WHERE a.compra_id = c.id)`, pedido.Titular, ahora).Scan(&enCurso)
	if err != nil {
		return dominio.Compra{}, err
	}
	if enCurso >= dominio.MaximoComprasEnCurso {
		return dominio.Compra{}, dominio.ErrDemasiadasCompras
	}
	compra := dominio.NuevaCompra(pedido.SalidaID, pedido.Tramo, pedido.Titular, ahora)
	err = tx.QueryRow(ctx, "INSERT INTO compras (salida_id, origen, destino, titular, vence_en) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		compra.SalidaID, compra.Tramo.Origen, compra.Tramo.Destino, compra.Titular, compra.VenceEn).Scan(&compra.ID)
	return compra, err
}

func guardarApartado(ctx context.Context, tx pgx.Tx, compra dominio.Compra, asiento int, necesitaPreferencial bool, ahora time.Time) error {
	if err := bloquear(ctx, tx, fmt.Sprintf("asiento:%d:%d", compra.SalidaID, asiento)); err != nil {
		return err
	}
	err := liberar(ctx, tx, `DELETE FROM apartados a USING compras c WHERE c.id = a.compra_id AND c.vence_en <= $5
		AND a.salida_id = $1 AND a.asiento = $2 AND a.origen < $4 AND a.destino > $3
		RETURNING a.salida_id, a.asiento, a.origen, a.destino`,
		compra.SalidaID, asiento, compra.Tramo.Origen, compra.Tramo.Destino, ahora)
	if err != nil {
		return err
	}
	var vendido bool
	err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM asientos_vendidos
		WHERE salida_id = $1 AND asiento = $2 AND origen < $4 AND destino > $3)`,
		compra.SalidaID, asiento, compra.Tramo.Origen, compra.Tramo.Destino).Scan(&vendido)
	if err != nil {
		return err
	}
	if vendido {
		return dominio.ErrAsientoOcupado
	}
	_, err = tx.Exec(ctx, "INSERT INTO apartados (compra_id, salida_id, asiento, origen, destino, necesita_preferencial) VALUES ($1, $2, $3, $4, $5, $6)",
		compra.ID, compra.SalidaID, asiento, compra.Tramo.Origen, compra.Tramo.Destino, necesitaPreferencial)
	var errPG *pgconn.PgError
	if errors.As(err, &errPG) && errPG.Code == codigoExclusion {
		return dominio.ErrAsientoOcupado
	}
	if err != nil {
		return err
	}
	return avisar(ctx, tx, apartado, cambio{SalidaID: compra.SalidaID, Asiento: asiento, Origen: compra.Tramo.Origen, Destino: compra.Tramo.Destino})
}

// bloquear toma un candado de la base que se suelta al terminar la transacción.
func bloquear(ctx context.Context, tx pgx.Tx, clave string) error {
	_, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", clave)
	return err
}

type consultor interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// leerCompra falla con dominio.ErrCompraNoExiste también si la compra es de otro titular, así nadie
// averigua que existe.
func leerCompra(ctx context.Context, db consultor, id, titular, bloqueo string) (dominio.Compra, error) {
	var uuid pgtype.UUID
	if err := uuid.Scan(id); err != nil {
		return dominio.Compra{}, dominio.ErrCompraNoExiste
	}
	compra := dominio.Compra{ID: id, Titular: titular}
	err := db.QueryRow(ctx, "SELECT salida_id, origen, destino, vence_en FROM compras WHERE id = $1 AND titular = $2"+bloqueo, uuid, titular).
		Scan(&compra.SalidaID, &compra.Tramo.Origen, &compra.Tramo.Destino, &compra.VenceEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Compra{}, dominio.ErrCompraNoExiste
	}
	if err != nil {
		return dominio.Compra{}, err
	}
	filas, err := db.Query(ctx, "SELECT asiento, necesita_preferencial FROM apartados WHERE compra_id = $1 ORDER BY asiento", uuid)
	if err != nil {
		return dominio.Compra{}, err
	}
	compra.Asientos, err = pgx.CollectRows(filas, pgx.RowToStructByPos[dominio.Apartado])
	return compra, err
}

// Compra devuelve la compra del titular con sus asientos.
func (r *Repositorio) Compra(ctx context.Context, compraID, titular string) (dominio.Compra, error) {
	compra, err := leerCompra(ctx, r.pool, compraID, titular, "")
	if err != nil {
		return dominio.Compra{}, fmt.Errorf("leer la compra: %w", err)
	}
	return compra, nil
}

// Soltar libera el asiento al instante. La compra que se queda sin asientos se borra, así no cuenta
// contra el límite y la siguiente empieza con sus 10 minutos. Soltar lo que ya no está apartado no es
// un error, porque el pedido puede llegar dos veces.
func (r *Repositorio) Soltar(ctx context.Context, compraID, titular string, asiento int) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		compra, err := leerCompra(ctx, tx, compraID, titular, " FOR UPDATE")
		if err != nil {
			return err
		}
		if err := sinPagoEnMarcha(ctx, tx, compra.ID); err != nil {
			return err
		}
		err = liberar(ctx, tx, "DELETE FROM apartados WHERE compra_id = $1 AND asiento = $2 RETURNING salida_id, asiento, origen, destino", compra.ID, asiento)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "DELETE FROM compras c WHERE c.id = $1 AND NOT EXISTS (SELECT 1 FROM apartados a WHERE a.compra_id = c.id)", compra.ID)
		return err
	})
	if err != nil && !errors.Is(err, dominio.ErrCompraNoExiste) {
		return fmt.Errorf("soltar el asiento %d: %w", asiento, err)
	}
	return nil
}

// LiberarVencidos borra las compras cuyo plazo venció, con sus apartados, avisa qué asientos quedan
// libres y dice cuántas compras eran. El mapa ya los ignora antes de que se borren.
func (r *Repositorio) LiberarVencidos(ctx context.Context, ahora time.Time) (int, error) {
	var compras int
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := liberar(ctx, tx, `DELETE FROM apartados a USING compras c WHERE c.id = a.compra_id AND c.vence_en <= $1
			RETURNING a.salida_id, a.asiento, a.origen, a.destino`, ahora)
		if err != nil {
			return err
		}
		borradas, err := tx.Exec(ctx, "DELETE FROM compras WHERE vence_en <= $1", ahora)
		compras = int(borradas.RowsAffected())
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("liberar los apartados vencidos: %w", err)
	}
	return compras, nil
}
