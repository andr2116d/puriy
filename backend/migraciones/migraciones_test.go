package migraciones_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
)

const (
	codigoRepetido       = "23505"
	codigoRestriccion    = "23514"
	codigoSinReferencia  = "23503"
	codigoExclusion      = "23P01"
	codigoSinPrivilegios = "42501"
)

func TestTerminales(t *testing.T) {
	pool := basedatosprueba.NuevaBaseMigrada(t)

	t.Run("no repite el nombre", func(t *testing.T) {
		ejecutarSinError(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Trujillo', 'Trujillo')")

		err := ejecutar(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Trujillo', 'Trujillo')")
		quiereCodigo(t, err, codigoRepetido)
	})

	t.Run("no acepta un nombre vacío", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('', 'Piura')")
		quiereCodigo(t, err, codigoRestriccion)
	})
}

func ejecutar(t *testing.T, pool *pgxpool.Pool, sql string, argumentos ...any) error {
	t.Helper()
	_, err := pool.Exec(t.Context(), sql, argumentos...)
	return err
}

func ejecutarSinError(t *testing.T, pool *pgxpool.Pool, sql string, argumentos ...any) {
	t.Helper()
	if err := ejecutar(t, pool, sql, argumentos...); err != nil {
		t.Fatalf("Exec(%q) = %v, quiere nil", sql, err)
	}
}

func quiereCodigo(t *testing.T, err error, codigo string) {
	t.Helper()
	var errPG *pgconn.PgError
	if !errors.As(err, &errPG) || errPG.Code != codigo {
		t.Errorf("error = %v, quiere el código %s de PostgreSQL", err, codigo)
	}
}
