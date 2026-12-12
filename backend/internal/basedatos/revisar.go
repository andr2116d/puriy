package basedatos

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Revision es lo que se sabe de la conexión a la base en un momento: si la conexión va cifrada y
// cuánto tardó en responder.
type Revision struct {
	TLS      bool
	Latencia time.Duration
}

// Revisar le pregunta a PostgreSQL si la sesión de esta conexión va cifrada; responder ya prueba que
// la base está arriba y que el usuario entra.
func Revisar(ctx context.Context, pool *pgxpool.Pool) (Revision, error) {
	inicio := time.Now()
	var revision Revision
	err := pool.QueryRow(ctx, "SELECT coalesce((SELECT ssl FROM pg_stat_ssl WHERE pid = pg_backend_pid()), false)").Scan(&revision.TLS)
	if err != nil {
		return Revision{}, fmt.Errorf("revisar la base: %w", err)
	}
	revision.Latencia = time.Since(inicio)
	return revision, nil
}
