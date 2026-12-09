package postgres_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
	"github.com/andr2116d/puriy/backend/internal/eventos/dominio"
	"github.com/andr2116d/puriy/backend/internal/eventos/postgres"
)

func guardarEventos(t *testing.T, base basedatosprueba.Base, tipos ...string) {
	t.Helper()
	tx, err := base.API.Begin(t.Context())
	if err != nil {
		t.Fatalf("abrir la transacción: %v", err)
	}
	for _, tipo := range tipos {
		if err := postgres.Guardar(t.Context(), tx, nuevoEvento(t, tipo, "compra-1")); err != nil {
			t.Fatalf("guardar %s: %v", tipo, err)
		}
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatalf("confirmar la transacción: %v", err)
	}
}

func tipos(eventos []dominio.Guardado) []string {
	var lista []string
	for _, evento := range eventos {
		lista = append(lista, evento.Evento.Tipo())
	}
	return lista
}

func TestBandeja(t *testing.T) {
	t.Run("entrega los pendientes en el orden en que se guardaron, hasta el máximo", func(t *testing.T) {
		base := basedatosprueba.Migrada(t)
		guardarEventos(t, base, "Primero", "Segundo", "Tercero")

		lote, err := postgres.NuevaBandeja(base.API).Tomar(t.Context(), 2)
		if err != nil {
			t.Fatalf("Tomar() = %v, quiere nil", err)
		}
		defer lote.Soltar(t.Context())

		if diff := cmp.Diff([]string{"Primero", "Segundo"}, tipos(lote.Eventos())); diff != "" {
			t.Errorf("Eventos() (-quiere +obtenido):\n%s", diff)
		}
		primero := lote.Eventos()[0]
		if primero.ID == "" || primero.Evento.Tema() != "ventas" || primero.Evento.Grupo() != "compra-1" {
			t.Errorf("primer evento = %+v, quiere su ID, el tema ventas y el grupo compra-1", primero)
		}
	})

	t.Run("confirmar marca solo los publicados y los demás siguen pendientes", func(t *testing.T) {
		base := basedatosprueba.Migrada(t)
		guardarEventos(t, base, "Primero", "Segundo", "Tercero")
		bandeja := postgres.NuevaBandeja(base.API)
		lote, err := bandeja.Tomar(t.Context(), 10)
		if err != nil {
			t.Fatalf("Tomar() = %v, quiere nil", err)
		}

		if err := lote.Confirmar(t.Context(), 1); err != nil {
			t.Fatalf("Confirmar(1) = %v, quiere nil", err)
		}

		siguiente, err := bandeja.Tomar(t.Context(), 10)
		if err != nil {
			t.Fatalf("segundo Tomar() = %v, quiere nil", err)
		}
		defer siguiente.Soltar(t.Context())
		if diff := cmp.Diff([]string{"Segundo", "Tercero"}, tipos(siguiente.Eventos())); diff != "" {
			t.Errorf("pendientes después de confirmar uno (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("soltar sin confirmar deja todo pendiente", func(t *testing.T) {
		base := basedatosprueba.Migrada(t)
		guardarEventos(t, base, "Primero")
		bandeja := postgres.NuevaBandeja(base.API)
		lote, err := bandeja.Tomar(t.Context(), 10)
		if err != nil {
			t.Fatalf("Tomar() = %v, quiere nil", err)
		}

		lote.Soltar(t.Context())

		otro, err := bandeja.Tomar(t.Context(), 10)
		if err != nil {
			t.Fatalf("segundo Tomar() = %v, quiere nil", err)
		}
		defer otro.Soltar(t.Context())
		if len(otro.Eventos()) != 1 {
			t.Errorf("pendientes después de soltar = %d, quiere 1", len(otro.Eventos()))
		}
	})

	t.Run("mientras un trabajador tiene su lote, otro recibe uno vacío", func(t *testing.T) {
		base := basedatosprueba.Migrada(t)
		guardarEventos(t, base, "Primero", "Segundo")
		bandeja := postgres.NuevaBandeja(base.API)
		primero, err := bandeja.Tomar(t.Context(), 10)
		if err != nil {
			t.Fatalf("Tomar() = %v, quiere nil", err)
		}
		defer primero.Soltar(t.Context())

		segundo, err := bandeja.Tomar(t.Context(), 10)
		if err != nil {
			t.Fatalf("Tomar() del segundo trabajador = %v, quiere nil", err)
		}
		defer segundo.Soltar(t.Context())

		if len(segundo.Eventos()) != 0 {
			t.Errorf("el segundo trabajador recibió %d eventos, quiere 0: dos trabajadores publicando desordenarían cada grupo", len(segundo.Eventos()))
		}
		if err := segundo.Confirmar(t.Context(), 0); err != nil {
			t.Errorf("Confirmar(0) de un lote vacío = %v, quiere nil", err)
		}
	})

	t.Run("sin pendientes entrega un lote vacío", func(t *testing.T) {
		base := basedatosprueba.Migrada(t)

		lote, err := postgres.NuevaBandeja(base.API).Tomar(t.Context(), 10)
		if err != nil {
			t.Fatalf("Tomar() = %v, quiere nil", err)
		}
		defer lote.Soltar(t.Context())

		if len(lote.Eventos()) != 0 {
			t.Errorf("Eventos() = %d, quiere 0", len(lote.Eventos()))
		}
	})
}
