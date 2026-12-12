package aplicacion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/manifiesto/aplicacion"
	manifiesto "github.com/andr2116d/puriy/backend/internal/manifiesto/dominio"
)

var ahoraDelCierre = time.Date(2027, 1, 11, 7, 10, 0, 0, time.UTC)

type cierresEnMemoria struct {
	porCerrar   []int64
	pendientes  []int64
	alCerrar    map[int64]error
	alLeer      error
	pedidoHasta time.Time
	cerradas    []int64
	guardados   []int64
}

func (c *cierresEnMemoria) SalidasPorCerrar(_ context.Context, hasta time.Time, _ int) ([]int64, error) {
	c.pedidoHasta = hasta
	return c.porCerrar, c.alLeer
}

// CerrarEmbarque deja la salida con su manifiesto pendiente, como la base.
func (c *cierresEnMemoria) CerrarEmbarque(_ context.Context, salidaID int64, _ time.Time) error {
	if err := c.alCerrar[salidaID]; err != nil {
		return err
	}
	c.cerradas = append(c.cerradas, salidaID)
	c.pendientes = append(c.pendientes, salidaID)
	return nil
}

func (c *cierresEnMemoria) ManifiestosPendientes(context.Context, int) ([]int64, error) {
	return c.pendientes, nil
}

func (c *cierresEnMemoria) ManifiestoGuardado(_ context.Context, salidaID int64, _ time.Time) error {
	c.guardados = append(c.guardados, salidaID)
	return nil
}

type impresorFalso struct {
	fallan    map[int64]bool
	generados []int64
}

func (i *impresorFalso) Generar(_ context.Context, salidaID int64) error {
	if i.fallan[salidaID] {
		return errors.New("el bucket no responde")
	}
	i.generados = append(i.generados, salidaID)
	return nil
}

func TestCerrarVencidos(t *testing.T) {
	cerrar := func(cierres *cierresEnMemoria, impresor *impresorFalso) error {
		return aplicacion.NuevoCierre(cierres, impresor, func() time.Time { return ahoraDelCierre }).CerrarVencidos(t.Context())
	}

	t.Run("cierra cada salida vencida y guarda su manifiesto", func(t *testing.T) {
		cierres := &cierresEnMemoria{porCerrar: []int64{7, 8}}
		impresor := &impresorFalso{}

		if err := cerrar(cierres, impresor); err != nil {
			t.Fatalf("CerrarVencidos() = %v", err)
		}
		if diff := cmp.Diff([]int64{7, 8}, cierres.cerradas); diff != "" {
			t.Errorf("salidas cerradas (-quiere +obtenido):\n%s", diff)
		}
		if diff := cmp.Diff([]int64{7, 8}, impresor.generados); diff != "" {
			t.Errorf("manifiestos generados (-quiere +obtenido):\n%s", diff)
		}
		if diff := cmp.Diff([]int64{7, 8}, cierres.guardados); diff != "" {
			t.Errorf("manifiestos anotados (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("espera unos minutos después de que el bus pasa por la última parada", func(t *testing.T) {
		cierres := &cierresEnMemoria{}

		if err := cerrar(cierres, &impresorFalso{}); err != nil {
			t.Fatalf("CerrarVencidos() = %v", err)
		}
		if quiere := ahoraDelCierre.Add(-manifiesto.EsperaParaCerrar); !cierres.pedidoHasta.Equal(quiere) {
			t.Errorf("salidas pedidas hasta %v, quiere %v", cierres.pedidoHasta, quiere)
		}
	})

	t.Run("un manifiesto que falla no se anota y los demás siguen", func(t *testing.T) {
		cierres := &cierresEnMemoria{porCerrar: []int64{7, 8}}
		impresor := &impresorFalso{fallan: map[int64]bool{7: true}}

		if err := cerrar(cierres, impresor); err == nil {
			t.Error("CerrarVencidos() = nil, quiere el error del manifiesto que falló")
		}
		if diff := cmp.Diff([]int64{8}, cierres.guardados); diff != "" {
			t.Errorf("manifiestos anotados (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("un cierre que falla no detiene a los demás", func(t *testing.T) {
		cierres := &cierresEnMemoria{porCerrar: []int64{7, 8}, alCerrar: map[int64]error{7: errors.New("la base no responde")}}
		impresor := &impresorFalso{}

		if err := cerrar(cierres, impresor); err == nil {
			t.Error("CerrarVencidos() = nil, quiere el error del cierre que falló")
		}
		if diff := cmp.Diff([]int64{8}, impresor.generados); diff != "" {
			t.Errorf("manifiestos generados (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("un manifiesto que quedó pendiente en otra vuelta se vuelve a intentar", func(t *testing.T) {
		cierres := &cierresEnMemoria{pendientes: []int64{5}}
		impresor := &impresorFalso{}

		if err := cerrar(cierres, impresor); err != nil {
			t.Fatalf("CerrarVencidos() = %v", err)
		}
		if diff := cmp.Diff([]int64{5}, cierres.guardados); diff != "" {
			t.Errorf("manifiestos anotados (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("si no puede leer las salidas, igual reintenta los manifiestos pendientes", func(t *testing.T) {
		cierres := &cierresEnMemoria{pendientes: []int64{5}, alLeer: errors.New("la base no responde")}

		if err := cerrar(cierres, &impresorFalso{}); err == nil {
			t.Error("CerrarVencidos() = nil, quiere el error al leer las salidas")
		}
		if diff := cmp.Diff([]int64{5}, cierres.guardados); diff != "" {
			t.Errorf("manifiestos anotados (-quiere +obtenido):\n%s", diff)
		}
	})
}
