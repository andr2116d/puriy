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
	rutas    map[int64]dominio.Ruta
	tarifas  map[int64][]dominio.Tarifa
	cambios  []aplicacion.Cambio
	falla    error
}

func nuevaBase() *baseEnMemoria {
	return &baseEnMemoria{
		salidas: map[int64]aplicacion.Salida{}, buses: map[int64][]int{}, vendidos: map[int64][]int{},
		rutas: map[int64]dominio.Ruta{}, tarifas: map[int64][]dominio.Tarifa{},
	}
}

func (b *baseEnMemoria) EnTransaccion(ctx context.Context, hacer func(aplicacion.Transaccion) error) error {
	tx := &transaccionEnMemoria{salidas: maps.Clone(b.salidas), tarifas: maps.Clone(b.tarifas), base: b, cambios: slices.Clone(b.cambios)}
	if err := hacer(tx); err != nil {
		return err
	}
	b.salidas, b.tarifas, b.cambios = tx.salidas, tx.tarifas, tx.cambios
	return nil
}

type transaccionEnMemoria struct {
	base    *baseEnMemoria
	salidas map[int64]aplicacion.Salida
	tarifas map[int64][]dominio.Tarifa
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

func (t *transaccionEnMemoria) Ruta(_ context.Context, id int64) (dominio.Ruta, error) {
	ruta, ok := t.base.rutas[id]
	if !ok {
		return dominio.Ruta{}, dominio.ErrNoExiste
	}
	return ruta, nil
}

// CrearSalidas rechaza, como la base, una salida del mismo bus que se cruza con otra.
func (t *transaccionEnMemoria) CrearSalidas(_ context.Context, nuevas []aplicacion.NuevaSalida) ([]int64, error) {
	ids := make([]int64, 0, len(nuevas))
	for _, n := range nuevas {
		for _, s := range t.salidas {
			if s.BusID == n.BusID && !s.Cancelada && n.SaleEn.Before(s.LlegaEn) && s.SaleEn.Before(n.LlegaEn) {
				return nil, dominio.ErrBusOcupado
			}
		}
		id := int64(len(t.salidas) + 1)
		t.salidas[id] = aplicacion.Salida{ID: id, RutaID: n.RutaID, BusID: n.BusID, SaleEn: n.SaleEn, LlegaEn: n.LlegaEn}
		t.tarifas[id] = n.Tarifas
		ids = append(ids, id)
	}
	return ids, nil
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

func TestProgramarRepetidas(t *testing.T) {
	lima := time.FixedZone("Lima", -5*60*60)
	ahora := func() time.Time { return time.Date(2027, 1, 1, 9, 0, 0, 0, lima) }
	primera := time.Date(2027, 1, 1, 20, 0, 0, 0, lima)
	tarifas := []dominio.Tarifa{
		{Tramo: dominio.Tramo{Origen: 1, Destino: 3}, TipoAsiento: "Cama 160°", PrecioCentimos: 9000},
		{Tramo: dominio.Tramo{Origen: 2, Destino: 3}, TipoAsiento: "Cama 160°", PrecioCentimos: 4500},
	}
	preparar := func(t *testing.T) *baseEnMemoria {
		t.Helper()
		ruta, err := dominio.NuevaRuta("Lima - Chiclayo", []dominio.Parada{
			{Terminal: "Terminal Lima"},
			{Terminal: "Terminal Trujillo", MinutosDesdeAnterior: 540},
			{Terminal: "Terminal Chiclayo", MinutosDesdeAnterior: 240},
		})
		if err != nil {
			t.Fatalf("NuevaRuta() = %v", err)
		}
		base := nuevaBase()
		base.rutas[7] = ruta
		base.buses[10] = asientosHasta(40)
		return base
	}
	programa := aplicacion.Programa{RutaID: 7, BusID: 10, PrimeraSalida: primera, Dias: 90, Tarifas: tarifas}

	t.Run("crea las 90 salidas con su llegada y sus tarifas", func(t *testing.T) {
		base := preparar(t)

		ids, err := aplicacion.NuevaProgramacion(base, ahora).ProgramarRepetidas(t.Context(), "admin-1", programa)
		if err != nil {
			t.Fatalf("ProgramarRepetidas() = %v, quiere nil", err)
		}

		if len(ids) != 90 || len(base.salidas) != 90 || len(base.cambios) != 90 {
			t.Fatalf("ProgramarRepetidas() = %d ids, %d salidas, %d cambios; quiere 90 de cada uno", len(ids), len(base.salidas), len(base.cambios))
		}
		ultima := base.salidas[ids[89]]
		quiere := aplicacion.Salida{ID: ids[89], RutaID: 7, BusID: 10, SaleEn: primera.AddDate(0, 0, 89), LlegaEn: primera.AddDate(0, 0, 89).Add(13 * time.Hour)}
		if diff := cmp.Diff(quiere, ultima); diff != "" {
			t.Errorf("última salida (-quiere +obtenido):\n%s", diff)
		}
		if diff := cmp.Diff(tarifas, base.tarifas[ids[89]]); diff != "" {
			t.Errorf("tarifas de la última salida (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("si el día 45 choca con otra salida del bus no crea ninguna", func(t *testing.T) {
		base := preparar(t)
		dia45 := primera.AddDate(0, 0, 44)
		base.salidas[500] = aplicacion.Salida{ID: 500, RutaID: 8, BusID: 10, SaleEn: dia45.Add(2 * time.Hour), LlegaEn: dia45.Add(20 * time.Hour)}

		_, err := aplicacion.NuevaProgramacion(base, ahora).ProgramarRepetidas(t.Context(), "admin-1", programa)

		if !errors.Is(err, dominio.ErrBusOcupado) {
			t.Errorf("ProgramarRepetidas() = %v, quiere %v", err, dominio.ErrBusOcupado)
		}
		if len(base.salidas) != 1 || len(base.cambios) != 0 {
			t.Errorf("tras el choque hay %d salidas y %d cambios, quiere solo la que ya estaba y ningún cambio", len(base.salidas), len(base.cambios))
		}
	})

	pruebas := []struct {
		nombre  string
		cambiar func(*aplicacion.Programa)
		quiere  error
	}{
		{nombre: "más de 90 días", cambiar: func(p *aplicacion.Programa) { p.Dias = 91 }, quiere: dominio.ErrFueraDeLosNoventaDias},
		{nombre: "una tarifa de un tramo que la ruta no tiene", cambiar: func(p *aplicacion.Programa) {
			p.Tarifas = []dominio.Tarifa{{Tramo: dominio.Tramo{Origen: 2, Destino: 4}, TipoAsiento: "Cama 160°", PrecioCentimos: 100}}
		}, quiere: dominio.ErrTarifaInvalida},
		{nombre: "sin tarifas", cambiar: func(p *aplicacion.Programa) { p.Tarifas = nil }, quiere: dominio.ErrTarifaInvalida},
		{nombre: "una ruta que no existe", cambiar: func(p *aplicacion.Programa) { p.RutaID = 99 }, quiere: dominio.ErrNoExiste},
		{nombre: "un bus que no existe", cambiar: func(p *aplicacion.Programa) { p.BusID = 99 }, quiere: dominio.ErrNoExiste},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			base := preparar(t)
			pedido := programa
			p.cambiar(&pedido)

			_, err := aplicacion.NuevaProgramacion(base, ahora).ProgramarRepetidas(t.Context(), "admin-1", pedido)
			if !errors.Is(err, p.quiere) || len(base.salidas) != 0 {
				t.Errorf("ProgramarRepetidas() = %v con %d salidas, quiere %v sin salidas", err, len(base.salidas), p.quiere)
			}
		})
	}
}
