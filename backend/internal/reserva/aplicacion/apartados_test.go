package aplicacion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	programacion "github.com/andr2116d/puriy/backend/internal/programacion/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

var ahora = time.Date(2027, 1, 10, 15, 0, 0, 0, time.UTC)

type reservasEnMemoria struct {
	mapa     dominio.Mapa
	apartado dominio.AsientoDelBus
}

func (r *reservasEnMemoria) Mapa(context.Context, int64, programacion.Tramo, string, time.Time) (dominio.Mapa, error) {
	return r.mapa, nil
}

func (r *reservasEnMemoria) Apartar(_ context.Context, pedido aplicacion.Pedido, asiento dominio.AsientoDelBus, ahora time.Time) (dominio.Compra, error) {
	r.apartado = asiento
	return dominio.NuevaCompra(pedido.SalidaID, pedido.Tramo, pedido.Titular, ahora), nil
}

func (r *reservasEnMemoria) Soltar(context.Context, string, string, int) error { return nil }

func (r *reservasEnMemoria) Compra(context.Context, string, string) (dominio.Compra, error) {
	return dominio.Compra{}, dominio.ErrCompraNoExiste
}

func nuevasReservas(pasaEn time.Duration) *reservasEnMemoria {
	return &reservasEnMemoria{mapa: dominio.Mapa{
		SalidaID:        7,
		PasaPorElOrigen: ahora.Add(pasaEn),
		Asientos:        []dominio.AsientoDelMapa{{Numero: 1, Preferencial: true}, {Numero: 12}},
	}}
}

func pedido(asiento int) aplicacion.Pedido {
	return aplicacion.Pedido{SalidaID: 7, Tramo: programacion.Tramo{Origen: 1, Destino: 2}, Titular: "sub-1", Asiento: asiento}
}

func TestApartar(t *testing.T) {
	pruebas := []struct {
		nombre  string
		pasaEn  time.Duration
		asiento int
		quiere  error
		apartar dominio.AsientoDelBus
	}{
		{nombre: "un asiento del bus", pasaEn: time.Hour, asiento: 12, apartar: dominio.AsientoDelBus{Numero: 12}},
		{nombre: "un preferencial lleva su marca", pasaEn: time.Hour, asiento: 1, apartar: dominio.AsientoDelBus{Numero: 1, Preferencial: true}},
		{nombre: "un asiento que el bus no tiene", pasaEn: time.Hour, asiento: 99, quiere: dominio.ErrAsientoNoExiste},
		{nombre: "el bus pasa en 30 minutos", pasaEn: 30 * time.Minute, asiento: 12, quiere: dominio.ErrViajeNoDisponible},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			reservas := nuevasReservas(p.pasaEn)
			apartados := aplicacion.NuevosApartados(reservas, func() time.Time { return ahora })

			_, err := apartados.Apartar(t.Context(), pedido(p.asiento))

			if !errors.Is(err, p.quiere) {
				t.Errorf("Apartar(%d) = %v, quiere %v", p.asiento, err, p.quiere)
			}
			if diff := cmp.Diff(p.apartar, reservas.apartado); diff != "" {
				t.Errorf("asiento apartado (-quiere +obtenido):\n%s", diff)
			}
		})
	}
}

func TestMapa(t *testing.T) {
	apartados := aplicacion.NuevosApartados(nuevasReservas(time.Minute), func() time.Time { return ahora })

	_, err := apartados.Mapa(t.Context(), 7, programacion.Tramo{Origen: 1, Destino: 2}, "")

	if !errors.Is(err, dominio.ErrViajeNoDisponible) {
		t.Errorf("Mapa() de un viaje que ya no se vende = %v, quiere %v", err, dominio.ErrViajeNoDisponible)
	}
}
