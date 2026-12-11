package aplicacion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type anuladorEnMemoria struct {
	cargo     string
	alAnular  error
	anuladas  int
	devueltas int
	motivo    string
	hechoPor  string
}

func (a *anuladorEnMemoria) Anular(_ context.Context, _, motivo, hechoPor string, _ time.Time) (string, error) {
	a.anuladas++
	a.motivo, a.hechoPor = motivo, hechoPor
	return a.cargo, a.alAnular
}

func (a *anuladorEnMemoria) Devuelta(context.Context, string) error {
	a.devueltas++
	return nil
}

type embarquesFalsos struct{ abordo bool }

func (e embarquesFalsos) Abordo(context.Context, string) (bool, error) { return e.abordo, nil }

func TestAnular(t *testing.T) {
	anular := func(t *testing.T, anulador *anuladorEnMemoria, pasarela *pasarelaFalsa, abordo bool, motivo string) (dominio.EstadoDeDevolucion, error) {
		t.Helper()
		servicio := aplicacion.NuevasAnulaciones(anulador, embarquesFalsos{abordo: abordo}, pasarela, func() time.Time { return ahora })
		return servicio.Anular(t.Context(), "venta-1", motivo, "supervisor-1")
	}

	t.Run("devuelve el dinero por la pasarela y lo anota", func(t *testing.T) {
		anulador, pasarela := &anuladorEnMemoria{cargo: "chr_1"}, &pasarelaFalsa{}
		estado, err := anular(t, anulador, pasarela, false, "el pasajero no viaja")
		if err != nil || estado != dominio.DevolucionHecha {
			t.Fatalf("estado = %q, %v; quiere %q", estado, err, dominio.DevolucionHecha)
		}
		if pasarela.devoluciones != 1 || anulador.devueltas != 1 {
			t.Errorf("devoluciones = %d, anotadas = %d; quiere 1 y 1", pasarela.devoluciones, anulador.devueltas)
		}
	})

	t.Run("guarda quién anuló y por qué, sin los espacios de los bordes", func(t *testing.T) {
		anulador := &anuladorEnMemoria{cargo: "chr_1"}
		if _, err := anular(t, anulador, &pasarelaFalsa{}, false, "  no viaja  "); err != nil {
			t.Fatal(err)
		}
		if anulador.motivo != "no viaja" || anulador.hechoPor != "supervisor-1" {
			t.Errorf("motivo = %q, hecho por = %q", anulador.motivo, anulador.hechoPor)
		}
	})

	t.Run("sin motivo no se anula nada", func(t *testing.T) {
		anulador, pasarela := &anuladorEnMemoria{cargo: "chr_1"}, &pasarelaFalsa{}
		_, err := anular(t, anulador, pasarela, false, "   ")
		if !errors.Is(err, dominio.ErrFaltaMotivo) || anulador.anuladas != 0 || pasarela.devoluciones != 0 {
			t.Errorf("err = %v, anuladas = %d, devoluciones = %d", err, anulador.anuladas, pasarela.devoluciones)
		}
	})

	t.Run("un pasajero que ya embarcó no se anula", func(t *testing.T) {
		anulador, pasarela := &anuladorEnMemoria{cargo: "chr_1"}, &pasarelaFalsa{}
		_, err := anular(t, anulador, pasarela, true, "error de venta")
		if !errors.Is(err, dominio.ErrYaEmbarco) || anulador.anuladas != 0 || pasarela.devoluciones != 0 {
			t.Errorf("err = %v, anuladas = %d, devoluciones = %d", err, anulador.anuladas, pasarela.devoluciones)
		}
	})

	t.Run("una venta ya anulada no devuelve el dinero otra vez", func(t *testing.T) {
		anulador, pasarela := &anuladorEnMemoria{cargo: "chr_1", alAnular: dominio.ErrVentaAnulada}, &pasarelaFalsa{}
		_, err := anular(t, anulador, pasarela, false, "otro intento")
		if !errors.Is(err, dominio.ErrVentaAnulada) || pasarela.devoluciones != 0 {
			t.Errorf("err = %v, devoluciones = %d; quiere ErrVentaAnulada y 0", err, pasarela.devoluciones)
		}
	})

	t.Run("si la pasarela falla la venta queda anulada con la devolución pendiente", func(t *testing.T) {
		anulador, pasarela := &anuladorEnMemoria{cargo: "chr_1"}, &pasarelaFalsa{devolucion: errors.New("sin red")}
		estado, err := anular(t, anulador, pasarela, false, "no viaja")
		if err != nil || estado != dominio.DevolucionPendiente {
			t.Fatalf("estado = %q, %v; quiere %q", estado, err, dominio.DevolucionPendiente)
		}
		if anulador.anuladas != 1 || anulador.devueltas != 0 {
			t.Errorf("anuladas = %d, devueltas = %d; quiere 1 y 0", anulador.anuladas, anulador.devueltas)
		}
	})

	t.Run("lo pagado en efectivo se registra en caja sin tocar la pasarela", func(t *testing.T) {
		anulador, pasarela := &anuladorEnMemoria{}, &pasarelaFalsa{}
		estado, err := anular(t, anulador, pasarela, false, "no viaja")
		if err != nil || estado != dominio.DevolucionEnCaja || pasarela.devoluciones != 0 {
			t.Errorf("estado = %q, %v, devoluciones = %d", estado, err, pasarela.devoluciones)
		}
	})
}

// Mientras el embarque no registre quién subió al bus, nadie ha embarcado.
func TestSinEmbarques(t *testing.T) {
	var embarques aplicacion.Embarques = aplicacion.SinEmbarques{}

	abordo, err := embarques.Abordo(t.Context(), "venta-1")

	if err != nil || abordo {
		t.Errorf("Abordo() = (%v, %v), quiere (false, nil)", abordo, err)
	}
}
