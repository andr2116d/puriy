package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/pasarela"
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

	t.Run("trae los viajes hechos y los comprados por hacer, también los anulados, y ninguno ajeno", func(t *testing.T) {
		viajes, err := repositorio.ViajesDelAnio(t.Context(), cuenta, ahora.AddDate(0, 0, 3))
		if err != nil {
			t.Fatalf("ViajesDelAnio() = %v", err)
		}
		porHacer, err := repositorio.ViajesDelAnio(t.Context(), cuenta, ahora)
		if err != nil || !cmp.Equal(porHacer, viajes) {
			t.Errorf("antes de salir trae %+v, %v; quiere los mismos %+v", porHacer, err, viajes)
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

// resumenesSinVencer guarda como la caché, pero nada vence: lo que cambia es porque se olvidó.
type resumenesSinVencer map[string]dominio.ResumenDeViajes

func (r resumenesSinVencer) Leer(_ context.Context, titular string) (dominio.ResumenDeViajes, bool) {
	resumen, hay := r[titular]
	return resumen, hay
}

func (r resumenesSinVencer) Guardar(_ context.Context, titular string, resumen dominio.ResumenDeViajes) {
	r[titular] = resumen
}

func (r resumenesSinVencer) Olvidar(_ context.Context, titular string) { delete(r, titular) }

// Quien abre su panel justo después de comprar ve la compra en el resumen, sin esperar a que venza
// lo guardado.
func TestElResumenCuentaLaCompraRecienHecha(t *testing.T) {
	_, repositorio, salida := conSalida(t)
	reloj := func() time.Time { return ahora }
	resumenes := resumenesSinVencer{}
	panel := aplicacion.NuevoMiResumen(repositorio, resumenes, reloj)
	pagos := aplicacion.NuevosPagos(repositorio, pasarela.Simulador{}, resumenes, reloj)
	cuenta := dominio.TitularDeCuenta("cuenta-ana")

	for compras := range 3 {
		resumen, err := panel.Ver(t.Context(), "cuenta-ana")
		if err != nil || resumen.Viajes != compras || resumen.TotalCentimos != int64(compras)*4500 {
			t.Fatalf("con %d compras, Ver() = %+v, %v", compras, resumen, err)
		}
		compra := conPasajero(t, repositorio, salida, cuenta, compras+1, "dni-"+string(rune('a'+compras)), ahora)
		if pago, err := pagos.Pagar(t.Context(), compra.ID, cuenta, "tkn_prueba_aprobada"); err != nil || pago.Estado != dominio.Aprobado {
			t.Fatalf("Pagar() = %+v, %v; quiere aprobado", pago, err)
		}
	}
}
