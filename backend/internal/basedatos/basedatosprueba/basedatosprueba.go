// Package basedatosprueba levanta para las pruebas de integración un PostgreSQL 18 como el de RDS,
// con el rol rds_iam y el usuario de la API que crea el entorno local.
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

// Base tiene dos entradas a la misma base: la del administrador, que corre las migraciones, y la de
// la API, con los mismos permisos que tiene en AWS.
type Base struct {
	Administrador *pgxpool.Pool
	API           *pgxpool.Pool
}

// ComoRDS levanta la base vacía, sin migraciones, y devuelve la entrada del administrador.
func ComoRDS(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, _ := levantar(t)
	return pool
}

// Migrada levanta la base con todas las migraciones aplicadas.
func Migrada(t *testing.T) Base {
	t.Helper()
	administrador, contenedor := levantar(t)
	if _, err := basedatos.Migrar(t.Context(), administrador, migraciones.Archivos); err != nil {
		t.Fatalf("aplicar las migraciones: %v", err)
	}
	cadena, err := contenedor.ConnectionString(t.Context(), "sslmode=disable")
	if err != nil {
		t.Fatalf("leer la conexión de PostgreSQL: %v", err)
	}
	opciones, err := pgxpool.ParseConfig(cadena)
	if err != nil {
		t.Fatalf("leer la configuración de la API: %v", err)
	}
	opciones.ConnConfig.User = "puriy_api"
	opciones.ConnConfig.Password = "puriy_api"
	api, err := pgxpool.NewWithConfig(t.Context(), opciones)
	if err != nil {
		t.Fatalf("abrir el pool de la API: %v", err)
	}
	t.Cleanup(api.Close)
	return Base{Administrador: administrador, API: api}
}

func levantar(t *testing.T) (*pgxpool.Pool, *tcpostgres.PostgresContainer) {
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
	return pool, contenedor
}

// scriptDeInicio ubica el script del entorno local desde este archivo, porque cada paquete corre
// sus pruebas desde su propia carpeta.
func scriptDeInicio(t *testing.T) string {
	t.Helper()
	_, archivo, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("ubicar el script de inicio de PostgreSQL")
	}
	return filepath.Join(filepath.Dir(archivo), "..", "..", "..", "..", "infra", "entornos", "local", "postgres", "inicio.sql")
}
