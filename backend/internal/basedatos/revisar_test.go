package basedatos_test

import (
	"context"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

func TestRevisar(t *testing.T) {
	t.Run("con la base arriba dice que responde y si la conexión va cifrada", func(t *testing.T) {
		config := nuevoPostgres(t, "secreta")
		config.Contrasena = "secreta"
		pool, err := basedatos.Conectar(t.Context(), config, nil)
		if err != nil {
			t.Fatalf("Conectar() = %v", err)
		}
		t.Cleanup(pool.Close)

		revision, err := basedatos.Revisar(t.Context(), pool)

		if err != nil {
			t.Fatalf("Revisar() = %v", err)
		}
		// El contenedor de prueba no tiene TLS; en AWS la conexión va con verify-full.
		if revision.TLS || revision.Latencia <= 0 {
			t.Errorf("Revisar() = %+v, quiere sin TLS y con una latencia medida", revision)
		}
	})

	t.Run("con la base caída devuelve el error", func(t *testing.T) {
		config := nuevoPostgres(t, "secreta")
		config.Contrasena = "secreta"
		pool, err := basedatos.Conectar(t.Context(), config, nil)
		if err != nil {
			t.Fatalf("Conectar() = %v", err)
		}
		pool.Close()

		if _, err := basedatos.Revisar(context.Background(), pool); err == nil {
			t.Error("Revisar() con el pool cerrado = nil, quiere un error")
		}
	})
}
