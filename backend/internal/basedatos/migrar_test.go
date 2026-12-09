package basedatos_test

import (
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
	"github.com/andr2116d/puriy/backend/migraciones"
)

// nuevaBaseComoRDS levanta un PostgreSQL 18 con el rol rds_iam, que en RDS ya existe, usando el
// mismo script del entorno local.
func nuevaBaseComoRDS(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		t.Skip("requiere Docker")
	}
	ctx := t.Context()
	contenedor, err := tcpostgres.Run(ctx, "postgres:18",
		tcpostgres.WithDatabase("puriy"),
		tcpostgres.WithUsername("puriy"),
		tcpostgres.WithPassword("puriy"),
		tcpostgres.WithInitScripts("../../../infra/entornos/local/postgres/inicio.sql"),
		tcpostgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, contenedor)
	if err != nil {
		t.Fatalf("levantar PostgreSQL: %v", err)
	}
	cadena, err := contenedor.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("leer la conexión de PostgreSQL: %v", err)
	}
	pool, err := pgxpool.New(ctx, cadena)
	if err != nil {
		t.Fatalf("abrir el pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestMigrar(t *testing.T) {
	t.Run("aplica las migraciones y la API queda con su rol", func(t *testing.T) {
		pool := nuevaBaseComoRDS(t)

		aplicadas, err := basedatos.Migrar(t.Context(), pool, migraciones.Archivos)
		if err != nil {
			t.Fatalf("Migrar() = %v, quiere nil", err)
		}
		if aplicadas == 0 {
			t.Error("Migrar() aplicó 0 migraciones en una base vacía, quiere al menos 1")
		}
		var conIAM bool
		if err := pool.QueryRow(t.Context(), "SELECT pg_has_role('puriy_api', 'rds_iam', 'member')").Scan(&conIAM); err != nil {
			t.Fatalf("consultar el rol de puriy_api: %v", err)
		}
		if !conIAM {
			t.Error("puriy_api no tiene rds_iam, quiere poder entrar con un token de IAM")
		}
	})

	t.Run("correrlas dos veces no aplica nada la segunda", func(t *testing.T) {
		pool := nuevaBaseComoRDS(t)
		if _, err := basedatos.Migrar(t.Context(), pool, migraciones.Archivos); err != nil {
			t.Fatalf("primer Migrar() = %v, quiere nil", err)
		}

		aplicadas, err := basedatos.Migrar(t.Context(), pool, migraciones.Archivos)
		if err != nil || aplicadas != 0 {
			t.Errorf("segundo Migrar() = (%d, %v), quiere (0, nil)", aplicadas, err)
		}
	})

	t.Run("dos tareas que arrancan a la vez no las aplican dos veces", func(t *testing.T) {
		pool := nuevaBaseComoRDS(t)
		var (
			wg         sync.WaitGroup
			mu         sync.Mutex
			total      int
			conErrores []error
		)
		for range 2 {
			wg.Go(func() {
				aplicadas, err := basedatos.Migrar(t.Context(), pool, migraciones.Archivos)
				mu.Lock()
				defer mu.Unlock()
				total += aplicadas
				if err != nil {
					conErrores = append(conErrores, err)
				}
			})
		}
		wg.Wait()

		if len(conErrores) != 0 {
			t.Fatalf("Migrar() a la vez = %v, quiere sin errores", conErrores)
		}
		var versiones int
		if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM goose_db_version WHERE version_id > 0").Scan(&versiones); err != nil {
			t.Fatalf("contar las migraciones registradas: %v", err)
		}
		if versiones != total {
			t.Errorf("migraciones registradas = %d, aplicadas entre las dos = %d, quiere iguales: ninguna corrió dos veces", versiones, total)
		}
	})
}
