// Package basedatosprueba levanta para las pruebas un PostgreSQL 18 que se comporta como el RDS de
// Puriy, con los mismos usuarios y las migraciones de la API.
package basedatosprueba

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
	"github.com/andr2116d/puriy/backend/migraciones"
)

// NuevaBase levanta un PostgreSQL 18 vacío, con el rol rds_iam que en RDS ya existe, y devuelve un
// pool del usuario dueño de las tablas. La prueba se salta con -short porque necesita Docker.
func NuevaBase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		t.Skip("requiere Docker")
	}
	ctx := t.Context()
	contenedor, err := tcpostgres.Run(ctx, "postgres:18",
		tcpostgres.WithDatabase("puriy"),
		tcpostgres.WithUsername("puriy"),
		tcpostgres.WithPassword("puriy"),
		tcpostgres.WithInitScripts(scriptDeInicio(t)),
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

// NuevaBaseMigrada levanta la base con todas las migraciones aplicadas por su dueño y devuelve un
// pool del usuario puriy_api, el mismo con que entra la API, así cada prueba también revisa sus
// permisos.
func NuevaBaseMigrada(t *testing.T) *pgxpool.Pool {
	t.Helper()
	duenio := NuevaBase(t)
	if _, err := basedatos.Migrar(t.Context(), duenio, migraciones.Archivos); err != nil {
		t.Fatalf("migrar la base: %v", err)
	}
	config := duenio.Config()
	config.ConnConfig.User = "puriy_api"
	config.ConnConfig.Password = "puriy_api"
	api, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatalf("abrir el pool de puriy_api: %v", err)
	}
	t.Cleanup(api.Close)
	return api
}

// El script vive en la infraestructura local; se busca desde este archivo porque cada prueba corre
// en la carpeta de su propio paquete.
func scriptDeInicio(t *testing.T) string {
	t.Helper()
	_, archivo, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("ubicar el script de inicio de PostgreSQL")
	}
	return filepath.Join(filepath.Dir(archivo), "..", "..", "..", "..", "infra", "entornos", "local", "postgres", "inicio.sql")
}
