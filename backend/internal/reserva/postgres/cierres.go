package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// SalidasPorCerrar lee las salidas que no se cancelaron y cuyo bus ya pasó por la última parada
// donde alguien sube, hasta ese momento. Van primero las que salieron antes.
func (r *Repositorio) SalidasPorCerrar(ctx context.Context, hasta time.Time, limite int) ([]int64, error) {
	filas, err := r.pool.Query(ctx, `SELECT s.id
		FROM salidas s
		WHERE NOT s.cancelada AND s.sale_en <= $1
			AND NOT EXISTS (SELECT 1 FROM cierres_de_embarque c WHERE c.salida_id = s.id)
			AND s.sale_en + make_interval(mins => (
				SELECT coalesce(sum(p.minutos_desde_anterior), 0) FROM paradas p
				WHERE p.ruta_id = s.ruta_id AND p.orden < (SELECT max(u.orden) FROM paradas u WHERE u.ruta_id = s.ruta_id))::int) <= $1
		ORDER BY s.sale_en, s.id
		LIMIT $2`, hasta, limite)
	if err != nil {
		return nil, fmt.Errorf("leer las salidas por cerrar: %w", err)
	}
	salidas, err := pgx.CollectRows(filas, pgx.RowTo[int64])
	if err != nil {
		return nil, fmt.Errorf("leer las salidas por cerrar: %w", err)
	}
	return salidas, nil
}

// CerrarEmbarque cierra la salida una sola vez: cerrarla de nuevo no cambia la hora del cierre. La
// salida se bloquea para que ningún embarque quede a medias mientras se cierra.
func (r *Repositorio) CerrarEmbarque(ctx context.Context, salidaID int64, ahora time.Time) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var id int64
		err := tx.QueryRow(ctx, "SELECT id FROM salidas WHERE id = $1 FOR UPDATE", salidaID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("la salida %d no existe", salidaID)
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO cierres_de_embarque (salida_id, cerrado_en) VALUES ($1, $2)
			ON CONFLICT (salida_id) DO NOTHING`, id, ahora)
		return err
	})
	if err != nil {
		return fmt.Errorf("cerrar el embarque de la salida %d: %w", salidaID, err)
	}
	return nil
}

// ManifiestosPendientes lee las salidas cerradas cuyo manifiesto todavía no se guardó, de la que se
// cerró antes a la que se cerró después.
func (r *Repositorio) ManifiestosPendientes(ctx context.Context, limite int) ([]int64, error) {
	filas, err := r.pool.Query(ctx, `SELECT salida_id FROM cierres_de_embarque
		WHERE manifiesto_en IS NULL ORDER BY cerrado_en, salida_id LIMIT $1`, limite)
	if err != nil {
		return nil, fmt.Errorf("leer los manifiestos pendientes: %w", err)
	}
	salidas, err := pgx.CollectRows(filas, pgx.RowTo[int64])
	if err != nil {
		return nil, fmt.Errorf("leer los manifiestos pendientes: %w", err)
	}
	return salidas, nil
}

// ManifiestoGuardado anota que el PDF del manifiesto de la salida ya está en el bucket.
func (r *Repositorio) ManifiestoGuardado(ctx context.Context, salidaID int64, ahora time.Time) error {
	_, err := r.pool.Exec(ctx, "UPDATE cierres_de_embarque SET manifiesto_en = $2 WHERE salida_id = $1", salidaID, ahora)
	if err != nil {
		return fmt.Errorf("anotar el manifiesto de la salida %d: %w", salidaID, err)
	}
	return nil
}
