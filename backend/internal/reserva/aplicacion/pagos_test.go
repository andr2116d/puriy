package aplicacion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type cobrosEnMemoria struct {
	pago        dominio.Pago
	repetido    bool
	alIniciar   error
	alConfirmar error
	rechazado   string
	revisado    bool
	devuelto    bool
	confirmados int
}

func (c *cobrosEnMemoria) Resumen(context.Context, string, string, time.Time) (dominio.Pago, error) {
	return c.pago, nil
}

func (c *cobrosEnMemoria) Iniciar(context.Context, string, string, time.Time) (dominio.Pago, bool, error) {
	return c.pago, !c.repetido, c.alIniciar
}

func (c *cobrosEnMemoria) Rechazar(_ context.Context, _ dominio.Pago, motivo string) error {
	c.rechazado = motivo
	return nil
}

func (c *cobrosEnMemoria) Revisar(context.Context, dominio.Pago, string, time.Time) error {
	c.revisado = true
	return nil
}

func (c *cobrosEnMemoria) Confirmar(_ context.Context, pago dominio.Pago, _ string, _ time.Time) (dominio.Pago, error) {
	c.confirmados++
	pago.Estado, pago.Codigo = dominio.Aprobado, "K7Q2MP"
	return pago, c.alConfirmar
}

func (c *cobrosEnMemoria) Devolver(context.Context, dominio.Pago, string) error {
	c.devuelto = true
	return nil
}

type pasarelaFalsa struct {
	cobro        error
	devolucion   error
	cobros       int
	devoluciones int
	plazo        time.Duration
}

func (p *pasarelaFalsa) Cobrar(ctx context.Context, _ aplicacion.Cobro) (string, error) {
	p.cobros++
	if limite, ok := ctx.Deadline(); ok {
		p.plazo = time.Until(limite)
	}
	return "chr_1", p.cobro
}

func (p *pasarelaFalsa) Devolver(context.Context, string) error {
	p.devoluciones++
	return p.devolucion
}

func TestPagar(t *testing.T) {
	pagar := func(t *testing.T, cobros *cobrosEnMemoria, pasarela *pasarelaFalsa) (dominio.Pago, error) {
		t.Helper()
		cobros.pago.ID, cobros.pago.MontoCentimos = "pago-1", 9000
		return aplicacion.NuevosPagos(cobros, pasarela, resumenesEnMemoria{}, func() time.Time { return ahora }).Pagar(t.Context(), "c-1", "sub-1", "tkn")
	}

	t.Run("con el cobro aprobado confirma la venta y espera a la pasarela 10 segundos", func(t *testing.T) {
		cobros, pasarela := &cobrosEnMemoria{}, &pasarelaFalsa{}

		pago, err := pagar(t, cobros, pasarela)

		if err != nil || pago.Codigo != "K7Q2MP" || pago.Estado != dominio.Aprobado {
			t.Errorf("Pagar() = (%+v, %v)", pago, err)
		}
		if pasarela.plazo <= 9*time.Second || pasarela.plazo > 10*time.Second {
			t.Errorf("plazo de la pasarela = %v, quiere 10 segundos", pasarela.plazo)
		}
	})

	t.Run("un pedido repetido no vuelve a cobrar", func(t *testing.T) {
		cobros, pasarela := &cobrosEnMemoria{repetido: true, pago: dominio.Pago{Estado: dominio.Aprobado, Codigo: "ABC234"}}, &pasarelaFalsa{}

		pago, err := pagar(t, cobros, pasarela)

		if err != nil || pago.Codigo != "ABC234" || pasarela.cobros != 0 {
			t.Errorf("Pagar() repetido = (%+v, %v) con %d cobros", pago, err, pasarela.cobros)
		}
	})

	t.Run("no cobra si los apartados vencieron", func(t *testing.T) {
		pasarela := &pasarelaFalsa{}

		_, err := pagar(t, &cobrosEnMemoria{alIniciar: dominio.ErrCompraVencida}, pasarela)

		if !errors.Is(err, dominio.ErrCompraVencida) || pasarela.cobros != 0 {
			t.Errorf("Pagar() = %v con %d cobros, quiere %v sin cobrar", err, pasarela.cobros, dominio.ErrCompraVencida)
		}
	})

	t.Run("un rechazo queda anotado y se explica", func(t *testing.T) {
		cobros := &cobrosEnMemoria{}

		_, err := pagar(t, cobros, &pasarelaFalsa{cobro: dominio.PagoRechazado{Motivo: "Fondos insuficientes"}})

		var rechazo dominio.PagoRechazado
		if !errors.As(err, &rechazo) || cobros.rechazado != "Fondos insuficientes" || cobros.confirmados != 0 {
			t.Errorf("Pagar() = %v, anotado %q", err, cobros.rechazado)
		}
	})

	inciertos := []struct {
		nombre   string
		cobros   *cobrosEnMemoria
		pasarela *pasarelaFalsa
	}{
		{nombre: "la pasarela no responde", cobros: &cobrosEnMemoria{}, pasarela: &pasarelaFalsa{cobro: context.DeadlineExceeded}},
		{nombre: "falla guardar la venta tras cobrar", cobros: &cobrosEnMemoria{alConfirmar: errors.New("sin base")}, pasarela: &pasarelaFalsa{}},
		{nombre: "falla la devolución", cobros: &cobrosEnMemoria{alConfirmar: dominio.ErrAsientoPerdido}, pasarela: &pasarelaFalsa{devolucion: errors.New("sin respuesta")}},
	}
	for _, p := range inciertos {
		t.Run(p.nombre+": queda en revisión", func(t *testing.T) {
			pago, err := pagar(t, p.cobros, p.pasarela)

			if err != nil || pago.Estado != dominio.EnRevision || !p.cobros.revisado {
				t.Errorf("Pagar() = (%q, %v), quiere en revisión", pago.Estado, err)
			}
		})
	}

	t.Run("si el asiento ya es de otro devuelve el dinero", func(t *testing.T) {
		cobros, pasarela := &cobrosEnMemoria{alConfirmar: dominio.ErrAsientoPerdido}, &pasarelaFalsa{}

		_, err := pagar(t, cobros, pasarela)

		if !errors.Is(err, dominio.ErrPagoDevuelto) || pasarela.devoluciones != 1 || !cobros.devuelto {
			t.Errorf("Pagar() = %v con %d devoluciones", err, pasarela.devoluciones)
		}
	})
}

func TestPagarOlvidaElResumen(t *testing.T) {
	const titular = "cuenta:ana"
	pruebas := []struct {
		nombre string
		cobros cobrosEnMemoria
		cobro  error
		olvida bool
	}{
		{nombre: "con la venta confirmada", olvida: true},
		{nombre: "con el pago en revisión, porque la venta puede confirmarse después", cobro: errors.New("sin respuesta"), olvida: true},
		{nombre: "con el pago rechazado lo guardado sigue valiendo", cobro: dominio.PagoRechazado{Motivo: "sin fondos"}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			resumenes := resumenesEnMemoria{titular: {Viajes: 1}, "cuenta:beto": {Viajes: 2}}
			p.cobros.pago = dominio.Pago{ID: "p-1", Titular: titular, MontoCentimos: 4500, Estado: dominio.EnCurso}

			_, _ = aplicacion.NuevosPagos(&p.cobros, &pasarelaFalsa{cobro: p.cobro}, resumenes, time.Now).Pagar(t.Context(), "c-1", titular, "tkn")

			if _, hay := resumenes[titular]; hay == p.olvida {
				t.Errorf("el resumen sigue guardado = %v, quiere %v", hay, !p.olvida)
			}
			if _, hay := resumenes["cuenta:beto"]; !hay {
				t.Error("se borró el resumen de otra cuenta")
			}
		})
	}
}
