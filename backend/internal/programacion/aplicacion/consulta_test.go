package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/programacion/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

type consultasEnMemoria struct {
	tarifas map[int64][]dominio.Tarifa
	salidas []aplicacion.ResumenSalida
}

func (c consultasEnMemoria) Tarifas(_ context.Context, salidaID int64) ([]dominio.Tarifa, error) {
	tarifas, ok := c.tarifas[salidaID]
	if !ok {
		return nil, dominio.ErrNoExiste
	}
	return tarifas, nil
}

func (c consultasEnMemoria) Salidas(_ context.Context, limite int) ([]aplicacion.ResumenSalida, error) {
	return c.salidas[:min(limite, len(c.salidas))], nil
}

func TestPrecioDeTramo(t *testing.T) {
	consultas := consultasEnMemoria{tarifas: map[int64][]dominio.Tarifa{1: {
		{Tramo: dominio.Tramo{Origen: 1, Destino: 4}, TipoAsiento: "Cama 160°", PrecioCentimos: 15000},
		{Tramo: dominio.Tramo{Origen: 2, Destino: 3}, TipoAsiento: "Cama 160°", PrecioCentimos: 4500},
	}}}
	consulta := aplicacion.NuevaConsulta(consultas)

	t.Run("Trujillo-Chiclayo cuesta lo que dice su tarifa", func(t *testing.T) {
		precio, err := consulta.PrecioDeTramo(t.Context(), 1, dominio.Tramo{Origen: 2, Destino: 3}, "Cama 160°")
		if err != nil || precio != 4500 {
			t.Errorf("PrecioDeTramo(2-3) = (%d, %v), quiere (4500, nil)", precio, err)
		}
	})

	t.Run("un tramo sin tarifa", func(t *testing.T) {
		_, err := consulta.PrecioDeTramo(t.Context(), 1, dominio.Tramo{Origen: 2, Destino: 4}, "Cama 160°")
		if !errors.Is(err, dominio.ErrSinTarifa) {
			t.Errorf("PrecioDeTramo(2-4) = %v, quiere %v", err, dominio.ErrSinTarifa)
		}
	})

	t.Run("una salida que no existe", func(t *testing.T) {
		_, err := consulta.PrecioDeTramo(t.Context(), 99, dominio.Tramo{Origen: 2, Destino: 3}, "Cama 160°")
		if !errors.Is(err, dominio.ErrNoExiste) {
			t.Errorf("PrecioDeTramo(salida 99) = %v, quiere %v", err, dominio.ErrNoExiste)
		}
	})
}

func TestSalidas(t *testing.T) {
	todas := make([]aplicacion.ResumenSalida, 120)
	for i := range todas {
		todas[i] = aplicacion.ResumenSalida{ID: int64(i + 1)}
	}
	consulta := aplicacion.NuevaConsulta(consultasEnMemoria{salidas: todas})

	pruebas := []struct {
		nombre string
		pedido int
		quiere int
	}{
		{nombre: "devuelve las pedidas", pedido: 10, quiere: 10},
		{nombre: "no devuelve más de 50 aunque se pidan más", pedido: 500, quiere: 50},
		{nombre: "sin un número devuelve 50", pedido: 0, quiere: 50},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			salidas, err := consulta.Salidas(t.Context(), p.pedido)
			if err != nil {
				t.Fatalf("Salidas(%d) = %v, quiere nil", p.pedido, err)
			}
			if diff := cmp.Diff(todas[:p.quiere], salidas); diff != "" {
				t.Errorf("Salidas(%d) (-quiere +obtenido):\n%s", p.pedido, diff)
			}
		})
	}
}
