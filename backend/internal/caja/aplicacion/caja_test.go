package aplicacion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/caja/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/caja/dominio"
)

var ahora = time.Date(2027, 1, 10, 13, 0, 0, 0, time.UTC)

type cajasEnMemoria struct {
	abierta  *dominio.Caja
	guardado *dominio.Cierre
}

func (c *cajasEnMemoria) Lugares(context.Context) ([]dominio.Lugar, error) { return nil, nil }

func (c *cajasEnMemoria) Abrir(_ context.Context, agente string, terminalID, inicial int64, ahora time.Time) error {
	if c.abierta != nil {
		return dominio.ErrCajaAbierta
	}
	c.abierta = &dominio.Caja{Agente: agente, Lugar: dominio.Lugar{ID: terminalID}, InicialCentimos: inicial, AbiertaEn: ahora}
	return nil
}

func (c *cajasEnMemoria) Abierta(context.Context, string) (dominio.Caja, error) {
	if c.abierta == nil {
		return dominio.Caja{}, dominio.ErrSinCaja
	}
	return *c.abierta, nil
}

func (c *cajasEnMemoria) Cerrar(ctx context.Context, agente string, cerrar func(dominio.Caja) (dominio.Cierre, error)) (dominio.Cierre, error) {
	caja, err := c.Abierta(ctx, agente)
	if err != nil {
		return dominio.Cierre{}, err
	}
	cierre, err := cerrar(caja)
	if err != nil {
		return dominio.Cierre{}, err
	}
	c.guardado, c.abierta = &cierre, nil
	return cierre, nil
}

func TestCaja(t *testing.T) {
	reloj := func() time.Time { return ahora }

	t.Run("abre la caja del turno y la devuelve", func(t *testing.T) {
		caja, err := aplicacion.NuevaCaja(&cajasEnMemoria{}, reloj).Abrir(t.Context(), "luis", 3, 100_00)

		if err != nil || caja.Agente != "luis" || caja.Lugar.ID != 3 || caja.InicialCentimos != 100_00 || !caja.AbiertaEn.Equal(ahora) {
			t.Errorf("Abrir() = (%+v, %v)", caja, err)
		}
	})

	t.Run("no abre con un monto imposible", func(t *testing.T) {
		cajas := &cajasEnMemoria{}
		for _, monto := range []int64{-1, dominio.MaximoDeCaja + 1} {
			if _, err := aplicacion.NuevaCaja(cajas, reloj).Abrir(t.Context(), "luis", 3, monto); !errors.Is(err, dominio.ErrMontoInvalido) || cajas.abierta != nil {
				t.Errorf("Abrir(%d) = %v, quiere %v sin abrir nada", monto, err, dominio.ErrMontoInvalido)
			}
		}
	})

	t.Run("cierra con lo contado y la hora del cierre", func(t *testing.T) {
		cajas := &cajasEnMemoria{abierta: &dominio.Caja{InicialCentimos: 50_00}}

		cierre, err := aplicacion.NuevaCaja(cajas, reloj).Cerrar(t.Context(), "luis", map[dominio.Medio]int64{dominio.Efectivo: 50_00})

		if err != nil || cierre.Diferencia() != 0 || !cierre.CerradaEn.Equal(ahora) || cajas.guardado == nil {
			t.Errorf("Cerrar() = (%+v, %v)", cierre, err)
		}
	})

	t.Run("si lo contado no es válido la caja sigue abierta", func(t *testing.T) {
		cajas := &cajasEnMemoria{abierta: &dominio.Caja{}}

		_, err := aplicacion.NuevaCaja(cajas, reloj).Cerrar(t.Context(), "luis", map[dominio.Medio]int64{dominio.Efectivo: -1})

		if !errors.Is(err, dominio.ErrMontoInvalido) || cajas.abierta == nil {
			t.Errorf("Cerrar() = %v, quiere %v y la caja abierta", err, dominio.ErrMontoInvalido)
		}
	})
}
