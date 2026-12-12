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

func TestFotosDelBus(t *testing.T) {
	ruta := rutaDelNorte(t)
	salida := ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	otro := ruta.nuevoBus(t, "PRY-002")
	ejecutar(t, ruta.pool, `INSERT INTO fotos_bus (clave, bus_id, subida_en) VALUES
		('originales/buses/1/b.jpg', $1, '2026-12-01 10:00-05'),
		('originales/buses/1/a.png', $1, '2026-12-01 09:00-05'),
		('originales/buses/2/c.jpg', $2, '2026-12-01 08:00-05')`, ruta.bus, otro)
	repositorio := postgres.NuevoRepositorio(ruta.pool)

	fotos, err := repositorio.FotosDelBus(t.Context(), salida)
	if err != nil {
		t.Fatalf("FotosDelBus() = %v", err)
	}

	if diff := cmp.Diff([]string{"originales/buses/1/a.png", "originales/buses/1/b.jpg"}, fotos); diff != "" {
		t.Errorf("FotosDelBus() (-quiere +tiene):\n%s", diff)
	}

	t.Run("un bus sin fotos no es un error", func(t *testing.T) {
		sinFotos := ruta.salidaEnBus(t, otro, enLima(t, "2026-12-12 20:00"))
		ejecutar(t, ruta.pool, "DELETE FROM fotos_bus WHERE bus_id = $1", otro)

		fotos, err := repositorio.FotosDelBus(t.Context(), sinFotos)
		if err != nil || len(fotos) != 0 {
			t.Errorf("FotosDelBus() = %v, %v; quiere ninguna foto y nil", fotos, err)
		}
	})
}
