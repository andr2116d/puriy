package aplicacion_test

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type anuladorEnMemoria struct {
	cargo     string
	medio     caja.Medio
	alAnular  error
	anuladas  int
	devueltas int
	motivo    string
	hechoPor  string
	buscado   string
}

func (a *anuladorEnMemoria) Anular(_ context.Context, _, motivo, hechoPor string, _ time.Time) (dominio.VentaAnulada, error) {
	a.anuladas++
	a.motivo, a.hechoPor = motivo, hechoPor
	return dominio.VentaAnulada{Titular: "cuenta:ana", Medio: cmp.Or(a.medio, caja.EnLinea), CargoID: a.cargo}, a.alAnular
}

func (a *anuladorEnMemoria) PorAnular(_ context.Context, codigo string) (dominio.VentaPorAnular, error) {
	a.buscado = codigo
	return dominio.VentaPorAnular{Codigo: codigo}, nil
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
		servicio := aplicacion.NuevasAnulaciones(anulador, embarquesFalsos{abordo: abordo}, pasarela, resumenesEnMemoria{}, func() time.Time { return ahora })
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

	t.Run("un motivo escrito en varias líneas se guarda en una, como va en la nota de crédito", func(t *testing.T) {
		anulador := &anuladorEnMemoria{cargo: "chr_1"}
		if _, err := anular(t, anulador, &pasarelaFalsa{}, false, "no viaja\n\tpor  salud"); err != nil || anulador.motivo != "no viaja por salud" {
			t.Errorf("motivo = %q, %v", anulador.motivo, err)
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

	t.Run("lo cobrado en la terminal se devuelve ahí, sin tocar la pasarela", func(t *testing.T) {
		for medio, quiere := range map[caja.Medio]dominio.EstadoDeDevolucion{
			caja.Efectivo: dominio.DevolucionEnCaja, caja.Tarjeta: dominio.DevolucionEnTerminal, caja.Yape: dominio.DevolucionEnTerminal,
		} {
			pasarela := &pasarelaFalsa{}
			estado, err := anular(t, &anuladorEnMemoria{medio: medio}, pasarela, false, "no viaja")
			if err != nil || estado != quiere || pasarela.devoluciones != 0 {
				t.Errorf("con %s: estado = %q, %v, devoluciones = %d; quiere %q", medio, estado, err, pasarela.devoluciones, quiere)
			}
		}
	})

	t.Run("un motivo más largo que el de la nota de crédito no pasa", func(t *testing.T) {
		anulador := &anuladorEnMemoria{cargo: "chr_1"}
		if _, err := anular(t, anulador, &pasarelaFalsa{}, false, strings.Repeat("ñ", dominio.MaximoMotivo)); err != nil {
			t.Errorf("con el máximo justo = %v", err)
		}
		_, err := anular(t, anulador, &pasarelaFalsa{}, false, strings.Repeat("ñ", dominio.MaximoMotivo+1))
		if !errors.Is(err, dominio.ErrMotivoLargo) || anulador.anuladas != 1 {
			t.Errorf("err = %v, anuladas = %d; quiere %v y una sola", err, anulador.anuladas, dominio.ErrMotivoLargo)
		}
	})
}

func TestBuscarUnaVentaPorAnular(t *testing.T) {
	buscar := func(codigo string) (*anuladorEnMemoria, error) {
		anulador := &anuladorEnMemoria{}
		_, err := aplicacion.NuevasAnulaciones(anulador, embarquesFalsos{}, &pasarelaFalsa{}, resumenesEnMemoria{}, time.Now).Buscar(t.Context(), codigo)
		return anulador, err
	}

	t.Run("acepta el código en minúsculas y con espacios a los lados", func(t *testing.T) {
		if anulador, err := buscar(" k7q2mp "); err != nil || anulador.buscado != "K7Q2MP" {
			t.Errorf("Buscar() buscó %q, %v; quiere K7Q2MP", anulador.buscado, err)
		}
	})

	t.Run("lo que no es un código no llega a la base", func(t *testing.T) {
		for _, codigo := range []string{"", "K7Q2", "K7Q2MPX", "K7Q2M%"} {
			if anulador, err := buscar(codigo); !errors.Is(err, dominio.ErrVentaNoExiste) || anulador.buscado != "" {
				t.Errorf("Buscar(%q) buscó %q, %v; quiere %v", codigo, anulador.buscado, err, dominio.ErrVentaNoExiste)
			}
		}
	})
}

func TestAnularOlvidaElResumen(t *testing.T) {
	for _, p := range []struct {
		nombre   string
		alAnular error
		olvida   bool
	}{
		{nombre: "la venta anulada deja de contar enseguida", olvida: true},
		{nombre: "si no se anuló, lo guardado sigue valiendo", alAnular: dominio.ErrYaEmbarco},
	} {
		t.Run(p.nombre, func(t *testing.T) {
			resumenes := resumenesEnMemoria{"cuenta:ana": {Viajes: 1}, "cuenta:beto": {Viajes: 2}}
			servicio := aplicacion.NuevasAnulaciones(&anuladorEnMemoria{cargo: "chr_1", alAnular: p.alAnular}, embarquesFalsos{}, &pasarelaFalsa{}, resumenes, time.Now)

			_, _ = servicio.Anular(t.Context(), "venta-1", "no viaja", "supervisor-1")

			if _, hay := resumenes["cuenta:ana"]; hay == p.olvida {
				t.Errorf("el resumen sigue guardado = %v, quiere %v", hay, !p.olvida)
			}
			if _, hay := resumenes["cuenta:beto"]; !hay {
				t.Error("se borró el resumen de otra cuenta")
			}
		})
	}
}
