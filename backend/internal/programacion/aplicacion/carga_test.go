package aplicacion_test

import (
	"context"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/programacion/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

type cargaEnMemoria struct {
	terminales map[string]dominio.Terminal
	rutas      []dominio.Ruta
	buses      []dominio.Bus
	salidas    []aplicacion.NuevaSalida
	cambios    []aplicacion.Cambio
}

func (c *cargaEnMemoria) EnTransaccionDeCarga(_ context.Context, hacer func(aplicacion.TransaccionDeCarga) error) error {
	copia := &cargaEnMemoria{terminales: map[string]dominio.Terminal{}}
	for k, v := range c.terminales {
		copia.terminales[k] = v
	}
	copia.rutas, copia.buses, copia.salidas, copia.cambios = c.rutas, c.buses, c.salidas, c.cambios
	if err := hacer(copia); err != nil {
		return err
	}
	*c = *copia
	return nil
}

func (c *cargaEnMemoria) HayRutas(context.Context) (bool, error) { return len(c.rutas) > 0, nil }

// GuardarTerminal sigue la regla del repositorio: una terminal que ya existe solo se completa si no
// tenía dirección.
func (c *cargaEnMemoria) GuardarTerminal(_ context.Context, terminal dominio.Terminal) error {
	if guardada, ok := c.terminales[terminal.Nombre]; ok && guardada.Direccion != "" {
		return nil
	}
	c.terminales[terminal.Nombre] = terminal
	return nil
}

func (c *cargaEnMemoria) GuardarRuta(_ context.Context, ruta dominio.Ruta) (int64, error) {
	c.rutas = append(c.rutas, ruta)
	return int64(len(c.rutas)), nil
}

func (c *cargaEnMemoria) GuardarBus(_ context.Context, bus dominio.Bus) (int64, error) {
	c.buses = append(c.buses, bus)
	return int64(len(c.buses)), nil
}

func (c *cargaEnMemoria) CrearSalidas(_ context.Context, salidas []aplicacion.NuevaSalida) ([]int64, error) {
	ids := make([]int64, len(salidas))
	for i := range salidas {
		c.salidas = append(c.salidas, salidas[i])
		ids[i] = int64(len(c.salidas))
	}
	return ids, nil
}

func (c *cargaEnMemoria) RegistrarCambio(_ context.Context, cambio aplicacion.Cambio) error {
	c.cambios = append(c.cambios, cambio)
	return nil
}

func TestCargarDatosIniciales(t *testing.T) {
	lima := time.FixedZone("Lima", -5*60*60)
	ahora := func() time.Time { return time.Date(2027, 1, 1, 9, 30, 0, 0, lima) }

	t.Run("carga 50 rutas con su bus y una semana de salidas", func(t *testing.T) {
		base := &cargaEnMemoria{terminales: map[string]dominio.Terminal{}}

		resumen, err := aplicacion.NuevaCargaInicial(base, ahora).Cargar(t.Context(), "admin-1")
		if err != nil {
			t.Fatalf("Cargar() = %v, quiere nil", err)
		}

		quiere := aplicacion.ResumenCarga{Rutas: 50, Buses: 50, Salidas: 350}
		if resumen != quiere || len(base.rutas) != 50 || len(base.buses) != 50 || len(base.salidas) != 350 {
			t.Errorf("Cargar() = %+v con %d rutas, %d buses y %d salidas; quiere %+v", resumen, len(base.rutas), len(base.buses), len(base.salidas), quiere)
		}
		if len(base.cambios) != 1 || base.cambios[0].HechoPor != "admin-1" {
			t.Errorf("cambios = %v, quiere uno hecho por admin-1", base.cambios)
		}
	})

	t.Run("Lima tiene otra terminal para embarcar en el norte de la ciudad", func(t *testing.T) {
		base := &cargaEnMemoria{terminales: map[string]dominio.Terminal{}}
		if _, err := aplicacion.NuevaCargaInicial(base, ahora).Cargar(t.Context(), "admin-1"); err != nil {
			t.Fatalf("Cargar() = %v, quiere nil", err)
		}

		if ciudad := base.terminales["Terminal Lima Norte"].Ciudad; ciudad != "Lima" {
			t.Errorf("ciudad de Terminal Lima Norte = %q, quiere Lima", ciudad)
		}
	})

	t.Run("cada terminal tiene una dirección y una referencia que dicen que son de ejemplo", func(t *testing.T) {
		base := &cargaEnMemoria{terminales: map[string]dominio.Terminal{}}
		if _, err := aplicacion.NuevaCargaInicial(base, ahora).Cargar(t.Context(), "admin-1"); err != nil {
			t.Fatalf("Cargar() = %v, quiere nil", err)
		}

		for nombre, terminal := range base.terminales {
			// La ciudad ya está en su columna: repetirla en la dirección la muestra dos veces.
			if terminal.Direccion == "" || strings.Contains(terminal.Direccion, terminal.Ciudad) || !strings.Contains(terminal.Referencia, "ejemplo") {
				t.Errorf("%s: dirección %q y referencia %q; quiere una calle sin la ciudad y que diga que es de ejemplo", nombre, terminal.Direccion, terminal.Referencia)
			}
		}
		if base.terminales["Terminal Lima"].Direccion == base.terminales["Terminal Lima Norte"].Direccion {
			t.Error("las dos terminales de Lima tienen la misma dirección")
		}
	})

	t.Run("las salidas empiezan mañana a las 20:00 de Lima y llegan según su ruta", func(t *testing.T) {
		base := &cargaEnMemoria{terminales: map[string]dominio.Terminal{}}
		if _, err := aplicacion.NuevaCargaInicial(base, ahora).Cargar(t.Context(), "admin-1"); err != nil {
			t.Fatalf("Cargar() = %v, quiere nil", err)
		}

		primera := base.salidas[0]
		quiere := time.Date(2027, 1, 2, 20, 0, 0, 0, lima)
		if !primera.SaleEn.Equal(quiere) || !primera.LlegaEn.Equal(quiere.Add(base.rutas[0].Duracion())) {
			t.Errorf("primera salida = %v a %v, quiere %v a %v", primera.SaleEn, primera.LlegaEn, quiere, quiere.Add(base.rutas[0].Duracion()))
		}
	})

	t.Run("cada salida tiene la tarifa de cada tramo en cada tipo de asiento de su bus", func(t *testing.T) {
		base := &cargaEnMemoria{terminales: map[string]dominio.Terminal{}}
		if _, err := aplicacion.NuevaCargaInicial(base, ahora).Cargar(t.Context(), "admin-1"); err != nil {
			t.Fatalf("Cargar() = %v, quiere nil", err)
		}

		for i, salida := range base.salidas {
			ruta, bus := base.rutas[salida.RutaID-1], base.buses[salida.BusID-1]
			paradas := len(ruta.Paradas)
			if quiere := paradas * (paradas - 1) / 2 * len(bus.Pisos); len(salida.Tarifas) != quiere {
				t.Fatalf("salida %d de %s tiene %d tarifas, quiere %d", i, ruta.Nombre, len(salida.Tarifas), quiere)
			}
			if _, err := dominio.NuevoTarifario(salida.Tarifas); err != nil {
				t.Fatalf("tarifas de la salida %d de %s = %v, quiere válidas", i, ruta.Nombre, err)
			}
		}
	})

	t.Run("cargar dos veces no repite nada", func(t *testing.T) {
		base := &cargaEnMemoria{terminales: map[string]dominio.Terminal{}}
		carga := aplicacion.NuevaCargaInicial(base, ahora)
		if _, err := carga.Cargar(t.Context(), "admin-1"); err != nil {
			t.Fatalf("primer Cargar() = %v, quiere nil", err)
		}

		resumen, err := carga.Cargar(t.Context(), "admin-1")
		if err != nil || !resumen.YaEstaban || len(base.rutas) != 50 || len(base.cambios) != 1 {
			t.Errorf("segundo Cargar() = (%+v, %v) con %d rutas y %d cambios, quiere YaEstaban y nada nuevo", resumen, err, len(base.rutas), len(base.cambios))
		}
	})

	t.Run("cargar de nuevo completa la dirección de las terminales cargadas antes de que existiera", func(t *testing.T) {
		base := &cargaEnMemoria{terminales: map[string]dominio.Terminal{}}
		carga := aplicacion.NuevaCargaInicial(base, ahora)
		if _, err := carga.Cargar(t.Context(), "admin-1"); err != nil {
			t.Fatalf("primer Cargar() = %v, quiere nil", err)
		}
		completas := maps.Clone(base.terminales)
		for nombre, terminal := range base.terminales {
			terminal.Direccion, terminal.Referencia = "", ""
			base.terminales[nombre] = terminal
		}

		resumen, err := carga.Cargar(t.Context(), "admin-1")

		if err != nil || !resumen.YaEstaban || len(base.rutas) != 50 || len(base.cambios) != 1 {
			t.Errorf("segundo Cargar() = (%+v, %v) con %d rutas y %d cambios, quiere YaEstaban y nada nuevo", resumen, err, len(base.rutas), len(base.cambios))
		}
		if diff := cmp.Diff(completas, base.terminales); diff != "" {
			t.Errorf("terminales (-quiere +tiene):\n%s", diff)
		}
	})

	t.Run("hay buses de distinta capacidad para probar el cambio de bus", func(t *testing.T) {
		base := &cargaEnMemoria{terminales: map[string]dominio.Terminal{}}
		if _, err := aplicacion.NuevaCargaInicial(base, ahora).Cargar(t.Context(), "admin-1"); err != nil {
			t.Fatalf("Cargar() = %v, quiere nil", err)
		}

		capacidades := map[int]bool{}
		for _, bus := range base.buses {
			capacidades[len(bus.Asientos)] = true
		}
		if !capacidades[36] || !capacidades[52] {
			t.Errorf("capacidades = %v, quiere buses de 36 y de 52 asientos", capacidades)
		}
	})
}
