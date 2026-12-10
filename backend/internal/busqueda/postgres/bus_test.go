package postgres_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
	"github.com/andr2116d/puriy/backend/internal/busqueda/postgres"
)

func TestPisosDelBus(t *testing.T) {
	ruta := rutaDelNorte(t)
	salida := ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	repositorio := postgres.NuevoRepositorio(ruta.pool)

	pisos, err := repositorio.PisosDelBus(t.Context(), salida)
	if err != nil {
		t.Fatalf("PisosDelBus() = %v", err)
	}

	quiere := []dominio.PisoDelBus{{Numero: 1, TipoAsiento: "Cama 160°", Asientos: 12}, {Numero: 2, TipoAsiento: "Cama 140°", Asientos: 4}}
	if diff := cmp.Diff(quiere, pisos); diff != "" {
		t.Errorf("PisosDelBus() (-quiere +tiene):\n%s", diff)
	}

	t.Run("una salida que no existe", func(t *testing.T) {
		if _, err := repositorio.PisosDelBus(t.Context(), salida+100); !errors.Is(err, dominio.ErrViajeNoEncontrado) {
			t.Errorf("PisosDelBus() = %v, quiere %v", err, dominio.ErrViajeNoEncontrado)
		}
	})
}
