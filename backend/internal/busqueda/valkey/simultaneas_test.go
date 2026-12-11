package valkey_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
	"github.com/andr2116d/puriy/backend/internal/busqueda/valkey"
)

// viajesLentos responde recién cuando se cierra liberar, para que las búsquedas se junten.
type viajesLentos struct {
	viajesContados
	liberar  chan struct{}
	lecturas atomic.Int32
}

func (v *viajesLentos) Viajes(context.Context, string, string, time.Time, time.Time) ([]dominio.Viaje, error) {
	v.lecturas.Add(1)
	<-v.liberar
	return v.viajes, nil
}

func TestBusquedasIgualesALaVezLeenLaBaseUnaSolaVez(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		base := &viajesLentos{viajesContados: viajesContados{viajes: []dominio.Viaje{viajeDePrueba(t)}}, liberar: make(chan struct{})}
		cache := valkey.NuevaCache(base)
		desde, hasta := dia(t, "2026-12-10")
		const personas = 20

		var busquedas sync.WaitGroup
		for range personas {
			busquedas.Go(func() {
				viajes, err := cache.Viajes(t.Context(), "Lima", "Trujillo", desde, hasta)
				if err != nil || len(viajes) != 1 {
					t.Errorf("Viajes() = %v, %v; quiere el viaje de la base", viajes, err)
				}
			})
		}
		synctest.Wait()
		close(base.liberar)
		busquedas.Wait()

		if lecturas := base.lecturas.Load(); lecturas != 1 {
			t.Errorf("lecturas de la base = %d, quiere 1 para %d búsquedas iguales a la vez", lecturas, personas)
		}
	})
}

// viajesQueRespetanElPlazo responde cuando se cierra liberar o falla si quien pidió se va antes.
type viajesQueRespetanElPlazo struct {
	viajesContados
	liberar chan struct{}
}

func (v *viajesQueRespetanElPlazo) Viajes(ctx context.Context, _, _ string, _, _ time.Time) ([]dominio.Viaje, error) {
	select {
	case <-v.liberar:
		return v.viajes, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestLaPrimeraBusquedaCanceladaNoHaceFallarALasQueEsperan(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		base := &viajesQueRespetanElPlazo{viajesContados: viajesContados{viajes: []dominio.Viaje{viajeDePrueba(t)}}, liberar: make(chan struct{})}
		cache := valkey.NuevaCache(base)
		desde, hasta := dia(t, "2026-12-10")

		primera, cancelar := context.WithCancel(t.Context())
		var busquedas sync.WaitGroup
		busquedas.Go(func() {
			if _, err := cache.Viajes(primera, "Lima", "Trujillo", desde, hasta); !errors.Is(err, context.Canceled) {
				t.Errorf("Viajes() de quien se fue = %v, quiere %v", err, context.Canceled)
			}
		})
		synctest.Wait()
		busquedas.Go(func() {
			viajes, err := cache.Viajes(t.Context(), "Lima", "Trujillo", desde, hasta)
			if err != nil || len(viajes) != 1 {
				t.Errorf("Viajes() de quien espera = %v, %v; quiere el viaje de la base", viajes, err)
			}
		})
		synctest.Wait()
		cancelar()
		synctest.Wait()
		close(base.liberar)
		busquedas.Wait()
	})
}
