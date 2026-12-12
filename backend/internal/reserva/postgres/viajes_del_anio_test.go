package postgres_test

import (
	"testing"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

func TestViajesDelAnio(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	cuenta := dominio.TitularDeCuenta("cuenta-ana")
	pagada := conVenta(t, pool, repositorio, salida, "ana", 1, "chr_1")
	anulada := conVenta(t, pool, repositorio, salida, "luis", 2, "chr_2")
	ajena := conVenta(t, pool, repositorio, salida, "marco", 3, "chr_3")
	aNombreDe(t, pool, pagada, cuenta)
	aNombreDe(t, pool, anulada, cuenta)
	aNombreDe(t, pool, ajena, dominio.TitularDeCuenta("cuenta-otra"))
	if _, err := repositorio.Anular(t.Context(), anulada, "no viaja", "supervisor-1", ahora); err != nil {
		t.Fatalf("Anular() = %v", err)
	}

	t.Run("trae los viajes que ya salieron, también los anulados, y ninguno ajeno", func(t *testing.T) {
		viajes, err := repositorio.ViajesDelAnio(t.Context(), cuenta, ahora.AddDate(0, 0, 3))
		if err != nil {
			t.Fatalf("ViajesDelAnio() = %v", err)
		}
		estados := map[string]dominio.EstadoDeViaje{}
		for _, viaje := range viajes {
			estados[viaje.Codigo] = viaje.Estado
		}
		quiere := map[string]dominio.EstadoDeViaje{
			codigoDeLaVenta(t, pool, pagada):  dominio.ViajePagado,
			codigoDeLaVenta(t, pool, anulada): dominio.ViajeAnulado,
		}
		if len(estados) != len(quiere) {
			t.Fatalf("viajes = %v, quiere %v", estados, quiere)
		}
		for codigo, estado := range quiere {
			if estados[codigo] != estado {
				t.Errorf("estado de %s = %q, quiere %q", codigo, estados[codigo], estado)
			}
		}
	})

	t.Run("no trae lo que todavia no sale", func(t *testing.T) {
		viajes, err := repositorio.ViajesDelAnio(t.Context(), cuenta, ahora)
		if err != nil {
			t.Fatalf("ViajesDelAnio() = %v", err)
		}
		if len(viajes) != 0 {
			t.Errorf("viajes = %d, quiere 0", len(viajes))
		}
	})

	t.Run("no trae lo de hace más de 12 meses", func(t *testing.T) {
		viajes, err := repositorio.ViajesDelAnio(t.Context(), cuenta, ahora.AddDate(1, 1, 0))
		if err != nil {
			t.Fatalf("ViajesDelAnio() = %v", err)
		}
		if len(viajes) != 0 {
			t.Errorf("viajes = %d, quiere 0", len(viajes))
		}
	})
}
