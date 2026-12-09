package postgres_test

import (
	"testing"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
	"github.com/andr2116d/puriy/backend/internal/eventos/dominio"
	"github.com/andr2116d/puriy/backend/internal/eventos/postgres"
)

func nuevoEvento(t *testing.T, tipo, grupo string) dominio.Evento {
	t.Helper()
	evento, err := dominio.Nuevo("ventas", tipo, grupo, []byte(`{"compra":"`+grupo+`"}`))
	if err != nil {
		t.Fatalf("armar el evento: %v", err)
	}
	return evento
}

func TestGuardar(t *testing.T) {
	t.Run("el evento queda guardado con la transacción del cambio", func(t *testing.T) {
		base := basedatosprueba.Migrada(t)
		tx, err := base.API.Begin(t.Context())
		if err != nil {
			t.Fatalf("abrir la transacción: %v", err)
		}

		if err := postgres.Guardar(t.Context(), tx, nuevoEvento(t, "VentaConfirmada", "compra-1")); err != nil {
			t.Fatalf("Guardar() = %v, quiere nil", err)
		}
		if err := tx.Commit(t.Context()); err != nil {
			t.Fatalf("confirmar la transacción: %v", err)
		}

		var tema, tipo, grupo, datos string
		err = base.API.QueryRow(t.Context(), "SELECT tema, tipo, grupo, datos::text FROM eventos").Scan(&tema, &tipo, &grupo, &datos)
		if err != nil {
			t.Fatalf("leer el evento guardado: %v", err)
		}
		if tema != "ventas" || tipo != "VentaConfirmada" || grupo != "compra-1" || datos != `{"compra": "compra-1"}` {
			t.Errorf("evento guardado = (%s, %s, %s, %s), quiere (ventas, VentaConfirmada, compra-1, sus datos)", tema, tipo, grupo, datos)
		}
	})

	t.Run("si el cambio se deshace, el evento tampoco queda", func(t *testing.T) {
		base := basedatosprueba.Migrada(t)
		tx, err := base.API.Begin(t.Context())
		if err != nil {
			t.Fatalf("abrir la transacción: %v", err)
		}
		if err := postgres.Guardar(t.Context(), tx, nuevoEvento(t, "VentaConfirmada", "compra-1")); err != nil {
			t.Fatalf("Guardar() = %v, quiere nil", err)
		}

		if err := tx.Rollback(t.Context()); err != nil {
			t.Fatalf("deshacer la transacción: %v", err)
		}

		var cantidad int
		if err := base.API.QueryRow(t.Context(), "SELECT count(*) FROM eventos").Scan(&cantidad); err != nil {
			t.Fatalf("contar los eventos: %v", err)
		}
		if cantidad != 0 {
			t.Errorf("eventos después de deshacer = %d, quiere 0: no hay evento sin cambio", cantidad)
		}
	})

	t.Run("cada evento recibe un ID distinto para deduplicarlo al publicarlo", func(t *testing.T) {
		base := basedatosprueba.Migrada(t)
		tx, err := base.API.Begin(t.Context())
		if err != nil {
			t.Fatalf("abrir la transacción: %v", err)
		}
		for range 2 {
			if err := postgres.Guardar(t.Context(), tx, nuevoEvento(t, "VentaConfirmada", "compra-1")); err != nil {
				t.Fatalf("Guardar() = %v, quiere nil", err)
			}
		}
		if err := tx.Commit(t.Context()); err != nil {
			t.Fatalf("confirmar la transacción: %v", err)
		}

		var distintos int
		if err := base.API.QueryRow(t.Context(), "SELECT count(DISTINCT id) FROM eventos").Scan(&distintos); err != nil {
			t.Fatalf("contar los IDs: %v", err)
		}
		if distintos != 2 {
			t.Errorf("IDs distintos = %d, quiere 2", distintos)
		}
	})
}
