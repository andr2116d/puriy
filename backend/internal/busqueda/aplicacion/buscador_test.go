package aplicacion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

type pedidoDeViajes struct {
	origen, destino string
	desde, hasta    time.Time
}

// Un origen o destino vacío en el pedido es cualquier ciudad.
type viajesEnMemoria struct {
	ciudades []string
	viajes   []dominio.Viaje
	desde    []dominio.Viaje
	hacia    []dominio.Viaje
	err      error
	pedidos  []pedidoDeViajes
}

func (v *viajesEnMemoria) Ciudades(context.Context) ([]string, error) {
	return v.ciudades, v.err
}

func (v *viajesEnMemoria) Viajes(_ context.Context, origen, destino string, desde, hasta time.Time) ([]dominio.Viaje, error) {
	v.pedidos = append(v.pedidos, pedidoDeViajes{origen: origen, destino: destino, desde: desde, hasta: hasta})
	return v.viajes, v.err
}

func (v *viajesEnMemoria) ViajesDesde(_ context.Context, origen string, desde, hasta time.Time) ([]dominio.Viaje, error) {
	v.pedidos = append(v.pedidos, pedidoDeViajes{origen: origen, desde: desde, hasta: hasta})
	return v.desde, v.err
}

func (v *viajesEnMemoria) ViajesHacia(_ context.Context, destino string, desde, hasta time.Time) ([]dominio.Viaje, error) {
	v.pedidos = append(v.pedidos, pedidoDeViajes{destino: destino, desde: desde, hasta: hasta})
	return v.hacia, v.err
}

func enLima(t *testing.T, texto string) time.Time {
	t.Helper()
	instante, err := time.ParseInLocation("2006-01-02 15:04", texto, dominio.ZonaLima())
	if err != nil {
		t.Fatalf("leer la hora %q: %v", texto, err)
	}
	return instante
}

func relojEn(t *testing.T, texto string) func() time.Time {
	t.Helper()
	instante := enLima(t, texto)
	return func() time.Time { return instante }
}

func viajeDeLas(t *testing.T, salidaID int64, hora string) dominio.Viaje {
	t.Helper()
	sube := enLima(t, hora)
	return dominio.Viaje{
		SalidaID:       salidaID,
		Sube:           dominio.Parada{Orden: 1, Ciudad: "Lima", Terminal: "Terminal Lima", Hora: sube},
		Baja:           dominio.Parada{Orden: 2, Ciudad: "Trujillo", Terminal: "Terminal Trujillo", Hora: sube.Add(9 * time.Hour)},
		Servicios:      []dominio.Servicio{{TipoAsiento: "Semicama", PrecioCentimos: 5400}},
		AsientosLibres: 36,
	}
}

func TestBuscar(t *testing.T) {
	t.Run("pide al repositorio el día buscado en la hora de Lima", func(t *testing.T) {
		viajes := &viajesEnMemoria{}

		if _, err := aplicacion.NuevoBuscador(viajes, relojEn(t, "2026-12-09 10:00")).Buscar(t.Context(), "Lima", "Trujillo", "2026-12-10"); err != nil {
			t.Fatalf("Buscar() = %v", err)
		}

		quiere := []pedidoDeViajes{{origen: "Lima", destino: "Trujillo", desde: enLima(t, "2026-12-10 00:00"), hasta: enLima(t, "2026-12-11 00:00")}}
		viajes.pedidos = viajes.pedidos[:1]
		if diff := cmp.Diff(quiere, viajes.pedidos, cmp.AllowUnexported(pedidoDeViajes{}), cmp.Comparer(time.Time.Equal)); diff != "" {
			t.Errorf("pedidos al repositorio (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("a las 19:35 oculta la salida de las 20:00", func(t *testing.T) {
		viajes := &viajesEnMemoria{viajes: []dominio.Viaje{viajeDeLas(t, 1, "2026-12-09 20:00"), viajeDeLas(t, 2, "2026-12-09 23:00")}}

		resultado, err := aplicacion.NuevoBuscador(viajes, relojEn(t, "2026-12-09 19:35")).Buscar(t.Context(), "Lima", "Trujillo", "2026-12-09")
		if err != nil {
			t.Fatalf("Buscar() = %v", err)
		}

		if len(resultado.Viajes) != 1 || resultado.Viajes[0].SalidaID != 2 {
			t.Errorf("Buscar() = %v, quiere solo la salida 2 de las 23:00", resultado.Viajes)
		}
	})

	t.Run("no consulta el repositorio si la búsqueda no es válida", func(t *testing.T) {
		viajes := &viajesEnMemoria{}

		_, err := aplicacion.NuevoBuscador(viajes, relojEn(t, "2026-12-09 10:00")).Buscar(t.Context(), "Lima", "Lima", "2026-12-10")

		if !errors.Is(err, dominio.ErrMismaCiudad) {
			t.Errorf("Buscar(Lima, Lima) = %v, quiere %v", err, dominio.ErrMismaCiudad)
		}
		if len(viajes.pedidos) != 0 {
			t.Errorf("hubo %d pedidos al repositorio, quiere ninguno", len(viajes.pedidos))
		}
	})

	t.Run("devuelve el error del repositorio", func(t *testing.T) {
		caida := errors.New("sin conexión")
		viajes := &viajesEnMemoria{err: caida}

		_, err := aplicacion.NuevoBuscador(viajes, relojEn(t, "2026-12-09 10:00")).Buscar(t.Context(), "Lima", "Trujillo", "2026-12-10")

		if !errors.Is(err, caida) {
			t.Errorf("Buscar() = %v, quiere %v", err, caida)
		}
	})
}

func tramo(t *testing.T, salidaID int64, origen, destino, sube, baja string) dominio.Viaje {
	t.Helper()
	return dominio.Viaje{
		SalidaID:       salidaID,
		Sube:           dominio.Parada{Orden: 1, Ciudad: origen, Terminal: "Terminal " + origen, Hora: enLima(t, sube)},
		Baja:           dominio.Parada{Orden: 2, Ciudad: destino, Terminal: "Terminal " + destino, Hora: enLima(t, baja)},
		Servicios:      []dominio.Servicio{{TipoAsiento: "Semicama", PrecioCentimos: 5000}},
		AsientosLibres: 20,
	}
}

func TestBuscarConexiones(t *testing.T) {
	t.Run("sin bus directo ofrece un cambio en una ciudad intermedia", func(t *testing.T) {
		viajes := &viajesEnMemoria{
			desde: []dominio.Viaje{tramo(t, 1, "Huaraz", "Lima", "2026-12-10 08:00", "2026-12-10 16:00")},
			hacia: []dominio.Viaje{tramo(t, 2, "Lima", "Ica", "2026-12-10 17:30", "2026-12-10 22:00")},
		}

		resultado, err := aplicacion.NuevoBuscador(viajes, relojEn(t, "2026-12-09 10:00")).Buscar(t.Context(), "Huaraz", "Ica", "2026-12-10")
		if err != nil {
			t.Fatalf("Buscar() = %v", err)
		}

		if len(resultado.Conexiones) != 1 || resultado.Conexiones[0].Primero.SalidaID != 1 || resultado.Conexiones[0].Segundo.SalidaID != 2 {
			t.Errorf("Buscar().Conexiones = %v, quiere la salida 1 con cambio a la 2", resultado.Conexiones)
		}
	})

	t.Run("el segundo bus se busca hasta el día siguiente", func(t *testing.T) {
		viajes := &viajesEnMemoria{}

		if _, err := aplicacion.NuevoBuscador(viajes, relojEn(t, "2026-12-09 10:00")).Buscar(t.Context(), "Huaraz", "Ica", "2026-12-10"); err != nil {
			t.Fatalf("Buscar() = %v", err)
		}

		quiere := []pedidoDeViajes{
			{origen: "Huaraz", destino: "Ica", desde: enLima(t, "2026-12-10 00:00"), hasta: enLima(t, "2026-12-11 00:00")},
			{origen: "Huaraz", desde: enLima(t, "2026-12-10 00:00"), hasta: enLima(t, "2026-12-11 00:00")},
			{destino: "Ica", desde: enLima(t, "2026-12-10 00:00"), hasta: enLima(t, "2026-12-12 00:00")},
		}
		if diff := cmp.Diff(quiere, viajes.pedidos, cmp.AllowUnexported(pedidoDeViajes{}), cmp.Comparer(time.Time.Equal)); diff != "" {
			t.Errorf("pedidos al repositorio (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("con bus directo no busca conexiones", func(t *testing.T) {
		viajes := &viajesEnMemoria{viajes: []dominio.Viaje{viajeDeLas(t, 1, "2026-12-10 20:00")}}

		resultado, err := aplicacion.NuevoBuscador(viajes, relojEn(t, "2026-12-09 10:00")).Buscar(t.Context(), "Lima", "Trujillo", "2026-12-10")
		if err != nil {
			t.Fatalf("Buscar() = %v", err)
		}

		if len(viajes.pedidos) != 1 || len(resultado.Conexiones) != 0 {
			t.Errorf("hubo %d pedidos y %d conexiones, quiere 1 pedido y ninguna conexión", len(viajes.pedidos), len(resultado.Conexiones))
		}
	})

	t.Run("no ofrece un primer bus que ya no se puede comprar", func(t *testing.T) {
		viajes := &viajesEnMemoria{
			desde: []dominio.Viaje{tramo(t, 1, "Huaraz", "Lima", "2026-12-09 20:00", "2026-12-10 04:00")},
			hacia: []dominio.Viaje{tramo(t, 2, "Lima", "Ica", "2026-12-10 06:00", "2026-12-10 10:00")},
		}

		resultado, err := aplicacion.NuevoBuscador(viajes, relojEn(t, "2026-12-09 19:40")).Buscar(t.Context(), "Huaraz", "Ica", "2026-12-09")
		if err != nil {
			t.Fatalf("Buscar() = %v", err)
		}

		if len(resultado.Conexiones) != 0 {
			t.Errorf("Buscar().Conexiones = %v, quiere ninguna", resultado.Conexiones)
		}
	})
}

func TestCiudades(t *testing.T) {
	viajes := &viajesEnMemoria{ciudades: []string{"Lima", "Trujillo"}}

	ciudades, err := aplicacion.NuevoBuscador(viajes, relojEn(t, "2026-12-09 10:00")).Ciudades(t.Context())
	if err != nil {
		t.Fatalf("Ciudades() = %v", err)
	}

	if diff := cmp.Diff([]string{"Lima", "Trujillo"}, ciudades); diff != "" {
		t.Errorf("Ciudades() (-quiere +obtenido):\n%s", diff)
	}
}
