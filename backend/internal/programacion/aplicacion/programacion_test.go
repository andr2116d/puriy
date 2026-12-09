package aplicacion_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/programacion/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

var errBaseCaida = errors.New("base caída")

// baseEnMemoria guarda los cambios de una transacción solo si termina sin error, como PostgreSQL.
type baseEnMemoria struct {
	salidas  map[int64]aplicacion.Salida
	buses    map[int64][]int
	vendidos map[int64][]int
	cambios  []aplicacion.Cambio
	falla    error
}

func nuevaBase() *baseEnMemoria {
	return &baseEnMemoria{salidas: map[int64]aplicacion.Salida{}, buses: map[int64][]int{}, vendidos: map[int64][]int{}}
}

func (b *baseEnMemoria) EnTransaccion(ctx context.Context, hacer func(aplicacion.Transaccion) error) error {
	tx := &transaccionEnMemoria{salidas: maps.Clone(b.salidas), base: b, cambios: slices.Clone(b.cambios)}
	if err := hacer(tx); err != nil {
		return err
	}
	b.salidas, b.cambios = tx.salidas, tx.cambios
	return nil
}

type transaccionEnMemoria struct {
	base    *baseEnMemoria
	salidas map[int64]aplicacion.Salida
	cambios []aplicacion.Cambio
}

func (t *transaccionEnMemoria) BloquearSalida(_ context.Context, id int64) (aplicacion.Salida, error) {
	salida, ok := t.salidas[id]
	if !ok {
		return aplicacion.Salida{}, dominio.ErrNoExiste
	}
	return salida, nil
}

func (t *transaccionEnMemoria) AsientosVendidos(_ context.Context, salidaID int64) ([]int, error) {
	return t.base.vendidos[salidaID], t.base.falla
}

func (t *transaccionEnMemoria) AsientosDelBus(_ context.Context, busID int64) ([]int, error) {
	asientos, ok := t.base.buses[busID]
	if !ok {
		return nil, dominio.ErrNoExiste
	}
	return asientos, nil
}

func (t *transaccionEnMemoria) CambiarBus(_ context.Context, salidaID, busID int64) error {
	salida := t.salidas[salidaID]
	salida.BusID = busID
	t.salidas[salidaID] = salida
	return nil
}

func (t *transaccionEnMemoria) RegistrarCambio(_ context.Context, cambio aplicacion.Cambio) error {
	t.cambios = append(t.cambios, cambio)
	return nil
}

func asientosHasta(n int) []int {
	numeros := make([]int, n)
	for i := range numeros {
		numeros[i] = i + 1
	}
	return numeros
}

func TestCambiarBus(t *testing.T) {
	sale := time.Date(2027, 1, 10, 20, 0, 0, 0, time.UTC)
	preparar := func() *baseEnMemoria {
		base := nuevaBase()
		base.salidas[1] = aplicacion.Salida{ID: 1, RutaID: 7, BusID: 10, SaleEn: sale, LlegaEn: sale.Add(16 * time.Hour)}
		base.buses[10] = asientosHasta(40)
		base.buses[20] = asientosHasta(36)
		base.buses[30] = asientosHasta(44)
		base.vendidos[1] = []int{3, 40}
		return base
	}

	t.Run("no cambia a un bus sin el asiento 40 vendido", func(t *testing.T) {
		base := preparar()

		err := aplicacion.NuevaProgramacion(base, time.Now).CambiarBus(t.Context(), "admin-1", 1, 20)

		if !errors.Is(err, dominio.ErrFaltanAsientosVendidos) {
			t.Errorf("CambiarBus(a 36 asientos) = %v, quiere %v", err, dominio.ErrFaltanAsientosVendidos)
		}
		if base.salidas[1].BusID != 10 || len(base.cambios) != 0 {
			t.Errorf("tras el rechazo, bus = %d y cambios = %v, quiere bus 10 y sin cambios", base.salidas[1].BusID, base.cambios)
		}
	})

	t.Run("cambia a un bus con todos los vendidos y registra quién fue", func(t *testing.T) {
		base := preparar()

		if err := aplicacion.NuevaProgramacion(base, time.Now).CambiarBus(t.Context(), "admin-1", 1, 30); err != nil {
			t.Fatalf("CambiarBus(a 44 asientos) = %v, quiere nil", err)
		}

		if base.salidas[1].BusID != 30 {
			t.Errorf("bus de la salida = %d, quiere 30", base.salidas[1].BusID)
		}
		quiere := []aplicacion.Cambio{{Entidad: "salida", EntidadID: 1, Accion: "cambiar_bus", HechoPor: "admin-1", Detalle: map[string]any{"busAnterior": int64(10), "busNuevo": int64(30)}}}
		if diff := cmp.Diff(quiere, base.cambios); diff != "" {
			t.Errorf("cambios (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("una salida cancelada no cambia de bus", func(t *testing.T) {
		base := preparar()
		salida := base.salidas[1]
		salida.Cancelada = true
		base.salidas[1] = salida

		err := aplicacion.NuevaProgramacion(base, time.Now).CambiarBus(t.Context(), "admin-1", 1, 30)
		if !errors.Is(err, dominio.ErrSalidaCancelada) {
			t.Errorf("CambiarBus(cancelada) = %v, quiere %v", err, dominio.ErrSalidaCancelada)
		}
	})

	t.Run("un bus que no existe", func(t *testing.T) {
		err := aplicacion.NuevaProgramacion(preparar(), time.Now).CambiarBus(t.Context(), "admin-1", 1, 99)
		if !errors.Is(err, dominio.ErrNoExiste) {
			t.Errorf("CambiarBus(bus 99) = %v, quiere %v", err, dominio.ErrNoExiste)
		}
	})

	t.Run("una salida que no existe", func(t *testing.T) {
		err := aplicacion.NuevaProgramacion(preparar(), time.Now).CambiarBus(t.Context(), "admin-1", 99, 30)
		if !errors.Is(err, dominio.ErrNoExiste) {
			t.Errorf("CambiarBus(salida 99) = %v, quiere %v", err, dominio.ErrNoExiste)
		}
	})

	t.Run("la base falla y no cambia nada", func(t *testing.T) {
		base := preparar()
		base.falla = errBaseCaida

		err := aplicacion.NuevaProgramacion(base, time.Now).CambiarBus(t.Context(), "admin-1", 1, 30)
		if !errors.Is(err, errBaseCaida) || base.salidas[1].BusID != 10 {
			t.Errorf("CambiarBus() con la base caída = %v y bus %d, quiere %v y bus 10", err, base.salidas[1].BusID, errBaseCaida)
		}
	})
}
