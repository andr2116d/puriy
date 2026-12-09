package basedatos

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// Migrar aplica las migraciones pendientes y devuelve cuántas aplicó. Varias tareas pueden arrancar
// a la vez: un candado de sesión de PostgreSQL hace que una espere a la otra, así ninguna migración
// corre dos veces.
// Cerrar la conexión de goose no cierra el pool de quien llama.
func Migrar(ctx context.Context, pool *pgxpool.Pool, archivos fs.FS) (aplicadas int, err error) {
	candado, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return 0, fmt.Errorf("crear el candado de las migraciones: %w", err)
	}
	db := stdlib.OpenDBFromPool(pool)
	defer func() {
		if errCerrar := db.Close(); errCerrar != nil && err == nil {
			err = fmt.Errorf("cerrar la conexión de las migraciones: %w", errCerrar)
		}
	}()
	migrador, err := goose.NewProvider(goose.DialectPostgres, db, archivos, goose.WithSessionLocker(candado))
	if err != nil {
		return 0, fmt.Errorf("preparar las migraciones: %w", err)
	}
	resultados, err := migrador.Up(ctx)
	if err != nil {
		return len(resultados), fmt.Errorf("aplicar las migraciones: %w", err)
	}
	return len(resultados), nil
}
