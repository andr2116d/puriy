package aplicacion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type lectorDeResumenFalso struct {
	viajes  []dominio.Viaje
	err     error
	titular string
	en      time.Time
}

func (l *lectorDeResumenFalso) ViajesDelAnio(_ context.Context, titular string, ahora time.Time) ([]dominio.Viaje, error) {
	l.titular = titular
	l.en = ahora
	return l.viajes, l.err
}

func TestMiResumen(t *testing.T) {
	ahora := time.Date(2027, 1, 20, 12, 0, 0, 0, time.UTC)

	t.Run("resume los viajes de la cuenta sin contar los anulados", func(t *testing.T) {
		lector := &lectorDeResumenFalso{viajes: []dominio.Viaje{
			{Origen: "Lima", Destino: "Trujillo", TotalCentimos: 4500, Estado: dominio.ViajePagado, Asientos: []dominio.AsientoDeViaje{{Tipo: "Cama 160°"}}},
			{Origen: "Lima", Destino: "Trujillo", TotalCentimos: 4500, Estado: dominio.ViajeEmbarcado, Asientos: []dominio.AsientoDeViaje{{Tipo: "Cama 160°"}}},
			{Origen: "Lima", Destino: "Piura", TotalCentimos: 9000, Estado: dominio.ViajeAnulado, Asientos: []dominio.AsientoDeViaje{{Tipo: "Cama 160°"}}},
		}}
		resumen, err := aplicacion.NuevoMiResumen(lector, func() time.Time { return ahora }).Ver(t.Context(), "ana")
		if err != nil {
			t.Fatalf("Ver() = %v", err)
		}
		quiere := dominio.ResumenDeViajes{
			Viajes:        2,
			TotalCentimos: 9000,
			RutaFrecuente: dominio.RutaFrecuente{Origen: "Lima", Destino: "Trujillo", Veces: 2},
			TipoMasUsado:  "Cama 160°",
		}
		if resumen != quiere {
			t.Errorf("Ver() = %+v, quiere %+v", resumen, quiere)
		}
	})

	t.Run("lee los viajes de la cuenta a la hora del reloj", func(t *testing.T) {
		lector := &lectorDeResumenFalso{}
		if _, err := aplicacion.NuevoMiResumen(lector, func() time.Time { return ahora }).Ver(t.Context(), "ana"); err != nil {
			t.Fatalf("Ver() = %v", err)
		}
		if lector.titular != dominio.TitularDeCuenta("ana") || !lector.en.Equal(ahora) {
			t.Errorf("leyo a %q en %v, quiere %q en %v", lector.titular, lector.en, dominio.TitularDeCuenta("ana"), ahora)
		}
	})

	t.Run("una cuenta sin viajes tiene el resumen en cero", func(t *testing.T) {
		resumen, err := aplicacion.NuevoMiResumen(&lectorDeResumenFalso{}, func() time.Time { return ahora }).Ver(t.Context(), "ana")
		if err != nil || resumen != (dominio.ResumenDeViajes{}) {
			t.Errorf("Ver() = %+v, %v; quiere un resumen vacio y sin error", resumen, err)
		}
	})

	t.Run("si el lector falla, devuelve el error", func(t *testing.T) {
		fallo := errors.New("base caida")
		lector := &lectorDeResumenFalso{err: fallo}
		_, err := aplicacion.NuevoMiResumen(lector, func() time.Time { return ahora }).Ver(t.Context(), "ana")
		if !errors.Is(err, fallo) {
			t.Errorf("Ver() = %v, quiere que envuelva %v", err, fallo)
		}
	})
}
