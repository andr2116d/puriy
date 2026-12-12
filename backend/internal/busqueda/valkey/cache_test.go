package valkey_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	valkeygo "github.com/valkey-io/valkey-go"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
	"github.com/andr2116d/puriy/backend/internal/busqueda/valkey"
)

const contrasena = "contrasena-de-prueba"

type viajesContados struct {
	viajes   []dominio.Viaje
	ciudades []string
	err      error
	pedidos  int
}

func (v *viajesContados) Ciudades(context.Context) ([]string, error) {
	v.pedidos++
	return v.ciudades, v.err
}

func (v *viajesContados) Viajes(context.Context, string, string, time.Time, time.Time) ([]dominio.Viaje, error) {
	v.pedidos++
	return v.viajes, v.err
}

func (v *viajesContados) ViajesDesde(context.Context, string, time.Time, time.Time) ([]dominio.Viaje, error) {
	v.pedidos++
	return v.viajes, v.err
}

func (v *viajesContados) ViajesHacia(context.Context, string, time.Time, time.Time) ([]dominio.Viaje, error) {
	v.pedidos++
	return v.viajes, v.err
}

type servidor struct {
	contenedor testcontainers.Container
	cliente    valkeygo.Client
	config     valkey.Configuracion
}

func levantarValkey(t *testing.T) servidor {
	t.Helper()
	if testing.Short() {
		t.Skip("requiere Docker")
	}
	ctx := t.Context()
	contenedor, err := testcontainers.Run(ctx, "valkey/valkey:8.0",
		testcontainers.WithExposedPorts("6379/tcp"),
		testcontainers.WithCmd("valkey-server", "--requirepass", contrasena),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("6379/tcp")),
	)
	testcontainers.CleanupContainer(t, contenedor)
	if err != nil {
		t.Fatalf("levantar Valkey: %v", err)
	}
	direccion, err := contenedor.PortEndpoint(ctx, "6379/tcp", "")
	if err != nil {
		t.Fatalf("leer la dirección de Valkey: %v", err)
	}
	config := valkey.Configuracion{Direccion: direccion, Contrasena: contrasena}
	cliente, err := valkey.Conectar(config)
	if err != nil {
		t.Fatalf("Conectar(%s) = %v", direccion, err)
	}
	t.Cleanup(cliente.Close)
	return servidor{contenedor: contenedor, cliente: cliente, config: config}
}

func cacheConectada(t *testing.T, s servidor, base *viajesContados) *valkey.Cache {
	t.Helper()
	cache := valkey.NuevaCache(base)
	cache.Conectar(t.Context(), func() (valkeygo.Client, error) { return valkey.Conectar(s.config) }, time.Millisecond)
	t.Cleanup(cache.Cerrar)
	return cache
}

func viajeDePrueba(t *testing.T) dominio.Viaje {
	t.Helper()
	sale := time.Date(2026, 12, 10, 8, 0, 0, 0, dominio.ZonaLima())
	return dominio.Viaje{
		SalidaID: 7,
		Sube:     dominio.Parada{Orden: 1, Ciudad: "Lima", Terminal: "Terminal Plaza Norte", Hora: sale},
		Baja:     dominio.Parada{Orden: 3, Ciudad: "Trujillo", Terminal: "Terminal Trujillo", Hora: sale.Add(9 * time.Hour)},
		Servicios: []dominio.Servicio{
			{TipoAsiento: "cama", PrecioCentimos: 12000},
			{TipoAsiento: "semicama", PrecioCentimos: 8000},
		},
		AsientosLibres: 12,
	}
}

func dia(t *testing.T, fecha string) (time.Time, time.Time) {
	t.Helper()
	desde, err := time.ParseInLocation(time.DateOnly, fecha, dominio.ZonaLima())
	if err != nil {
		t.Fatalf("leer la fecha %q: %v", fecha, err)
	}
	return desde, desde.AddDate(0, 0, 1)
}

func TestViajesGuardados(t *testing.T) {
	s := levantarValkey(t)
	ctx := t.Context()

	// Cada búsqueda de la tabla guarda su propia lectura y la siguiente vez no llega a la base.
	busquedas := []struct {
		nombre string
		buscar func(c *valkey.Cache, fecha string) ([]dominio.Viaje, error)
	}{
		{nombre: "de una ciudad a otra", buscar: func(c *valkey.Cache, fecha string) ([]dominio.Viaje, error) {
			desde, hasta := dia(t, fecha)
			return c.Viajes(ctx, "Lima", "Trujillo", desde, hasta)
		}},
		{nombre: "desde una ciudad", buscar: func(c *valkey.Cache, fecha string) ([]dominio.Viaje, error) {
			desde, hasta := dia(t, fecha)
			return c.ViajesDesde(ctx, "Lima", desde, hasta)
		}},
		{nombre: "hacia una ciudad", buscar: func(c *valkey.Cache, fecha string) ([]dominio.Viaje, error) {
			desde, hasta := dia(t, fecha)
			return c.ViajesHacia(ctx, "Trujillo", desde, hasta)
		}},
	}
	for i, b := range busquedas {
		t.Run(b.nombre, func(t *testing.T) {
			base := &viajesContados{viajes: []dominio.Viaje{viajeDePrueba(t)}}
			cache := cacheConectada(t, s, base)
			fecha := fmt.Sprintf("2026-12-%02d", 10+i)

			primera, err := b.buscar(cache, fecha)
			if err != nil {
				t.Fatalf("primera búsqueda: %v", err)
			}
			segunda, err := b.buscar(cache, fecha)
			if err != nil {
				t.Fatalf("segunda búsqueda: %v", err)
			}
			if diff := cmp.Diff(base.viajes, segunda); diff != "" {
				t.Errorf("la segunda búsqueda (-quiere +obtenido):\n%s", diff)
			}
			if diff := cmp.Diff(primera, segunda); diff != "" {
				t.Errorf("las dos búsquedas difieren (-primera +segunda):\n%s", diff)
			}
			if base.pedidos != 1 {
				t.Errorf("pedidos a la base = %d, quiere 1", base.pedidos)
			}
		})
	}
}

func TestOtraBusquedaLlegaALaBase(t *testing.T) {
	s := levantarValkey(t)
	ctx := t.Context()
	base := &viajesContados{viajes: []dominio.Viaje{viajeDePrueba(t)}}
	cache := cacheConectada(t, s, base)
	desde, hasta := dia(t, "2026-12-10")
	otroDesde, otroHasta := dia(t, "2026-12-11")

	for _, pedido := range []struct {
		origen, destino string
		desde, hasta    time.Time
	}{
		{"Lima", "Trujillo", desde, hasta},
		{"Lima", "Trujillo", otroDesde, otroHasta},
		{"Lima", "Chiclayo", desde, hasta},
		{"Huaraz", "Trujillo", desde, hasta},
	} {
		if _, err := cache.Viajes(ctx, pedido.origen, pedido.destino, pedido.desde, pedido.hasta); err != nil {
			t.Fatalf("Viajes(%s, %s) = %v", pedido.origen, pedido.destino, err)
		}
	}
	if base.pedidos != 4 {
		t.Errorf("pedidos a la base = %d, quiere 4: cada ruta y cada día se guardan aparte", base.pedidos)
	}
}

func TestUnDiaSinViajesTambienSeGuarda(t *testing.T) {
	s := levantarValkey(t)
	ctx := t.Context()
	base := &viajesContados{}
	cache := cacheConectada(t, s, base)
	desde, hasta := dia(t, "2026-12-10")

	for range 2 {
		viajes, err := cache.Viajes(ctx, "Huaraz", "Lima", desde, hasta)
		if err != nil {
			t.Fatalf("Viajes() = %v", err)
		}
		if len(viajes) != 0 {
			t.Errorf("Viajes() = %v, quiere ninguno", viajes)
		}
	}
	if base.pedidos != 1 {
		t.Errorf("pedidos a la base = %d, quiere 1", base.pedidos)
	}
}

func TestLaBusquedaSeGuardaQuinceSegundos(t *testing.T) {
	s := levantarValkey(t)
	ctx := t.Context()
	cache := cacheConectada(t, s, &viajesContados{viajes: []dominio.Viaje{viajeDePrueba(t)}})
	desde, hasta := dia(t, "2026-12-10")

	if _, err := cache.Viajes(ctx, "Lima", "Trujillo", desde, hasta); err != nil {
		t.Fatalf("Viajes() = %v", err)
	}
	llaves, err := s.cliente.Do(ctx, s.cliente.B().Keys().Pattern("*").Build()).AsStrSlice()
	if err != nil || len(llaves) != 1 {
		t.Fatalf("llaves guardadas = %v, %v; quiere una", llaves, err)
	}
	vida, err := s.cliente.Do(ctx, s.cliente.B().Pttl().Key(llaves[0]).Build()).AsInt64()
	if err != nil {
		t.Fatalf("PTTL(%s) = %v", llaves[0], err)
	}
	if vida <= 0 || vida > 15_000 {
		t.Errorf("PTTL(%s) = %d ms, quiere hasta 15 segundos", llaves[0], vida)
	}
}

func TestUnErrorDeLaBaseNoSeGuarda(t *testing.T) {
	s := levantarValkey(t)
	ctx := t.Context()
	errBase := errors.New("la base no responde")
	base := &viajesContados{err: errBase}
	cache := cacheConectada(t, s, base)
	desde, hasta := dia(t, "2026-12-10")

	for range 2 {
		if _, err := cache.Viajes(ctx, "Lima", "Trujillo", desde, hasta); !errors.Is(err, errBase) {
			t.Errorf("Viajes() = %v, quiere %v", err, errBase)
		}
	}
	if base.pedidos != 2 {
		t.Errorf("pedidos a la base = %d, quiere 2", base.pedidos)
	}
}

func TestSiValkeyFallaBuscaEnLaBase(t *testing.T) {
	s := levantarValkey(t)
	ctx := t.Context()
	base := &viajesContados{viajes: []dominio.Viaje{viajeDePrueba(t)}}
	cache := cacheConectada(t, s, base)
	desde, hasta := dia(t, "2026-12-10")
	if err := s.contenedor.Stop(ctx, nil); err != nil {
		t.Fatalf("detener Valkey: %v", err)
	}

	viajes, err := cache.Viajes(ctx, "Lima", "Trujillo", desde, hasta)
	if err != nil {
		t.Fatalf("Viajes() = %v, quiere los viajes de la base", err)
	}
	if diff := cmp.Diff(base.viajes, viajes); diff != "" {
		t.Errorf("Viajes() (-quiere +obtenido):\n%s", diff)
	}
}

func TestLasCiudadesVanDirectoALaBase(t *testing.T) {
	s := levantarValkey(t)
	base := &viajesContados{ciudades: []string{"Lima", "Trujillo"}}
	cache := cacheConectada(t, s, base)

	ciudades, err := cache.Ciudades(t.Context())
	if err != nil {
		t.Fatalf("Ciudades() = %v", err)
	}
	if diff := cmp.Diff(base.ciudades, ciudades); diff != "" {
		t.Errorf("Ciudades() (-quiere +obtenido):\n%s", diff)
	}
}

func TestSinValkeyBuscaEnLaBase(t *testing.T) {
	base := &viajesContados{viajes: []dominio.Viaje{viajeDePrueba(t)}}
	cache := valkey.NuevaCache(base)
	desde, hasta := dia(t, "2026-12-10")

	for range 2 {
		viajes, err := cache.Viajes(t.Context(), "Lima", "Trujillo", desde, hasta)
		if err != nil {
			t.Fatalf("Viajes() = %v, quiere los viajes de la base", err)
		}
		if diff := cmp.Diff(base.viajes, viajes); diff != "" {
			t.Errorf("Viajes() (-quiere +obtenido):\n%s", diff)
		}
	}
	if base.pedidos != 2 {
		t.Errorf("pedidos a la base = %d, quiere 2: sin Valkey no hay dónde guardar", base.pedidos)
	}
}

func TestVuelveAIntentarConectarseHastaLograrlo(t *testing.T) {
	s := levantarValkey(t)
	base := &viajesContados{viajes: []dominio.Viaje{viajeDePrueba(t)}}
	cache := valkey.NuevaCache(base)
	t.Cleanup(cache.Cerrar)
	intentos := 0
	abrir := func() (valkeygo.Client, error) {
		intentos++
		if intentos < 3 {
			return nil, errors.New("Valkey todavía no responde")
		}
		return valkey.Conectar(s.config)
	}

	if cache.Cliente() != nil {
		t.Fatal("Cliente() antes de conectar, quiere nil")
	}

	cache.Conectar(t.Context(), abrir, time.Millisecond)

	if cache.Cliente() == nil {
		t.Error("Cliente() = nil, quiere el cliente que otros pueden compartir")
	}
	if intentos != 3 {
		t.Errorf("intentos = %d, quiere 3", intentos)
	}
	desde, hasta := dia(t, "2026-12-10")
	for range 2 {
		if _, err := cache.Viajes(t.Context(), "Lima", "Trujillo", desde, hasta); err != nil {
			t.Fatalf("Viajes() = %v", err)
		}
	}
	if base.pedidos != 1 {
		t.Errorf("pedidos a la base = %d, quiere 1: ya conectada, la segunda búsqueda sale de Valkey", base.pedidos)
	}
}

func TestDejaDeIntentarConectarseAlApagar(t *testing.T) {
	cache := valkey.NuevaCache(&viajesContados{})
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	intentos := 0

	cache.Conectar(ctx, func() (valkeygo.Client, error) {
		intentos++
		return nil, errors.New("Valkey no responde")
	}, time.Hour)

	if intentos != 1 {
		t.Errorf("intentos = %d, quiere 1: al apagar no se espera otro intento", intentos)
	}
}
