package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type respuesta struct {
	publicados int
	err        error
}

type publicacionEnMemoria struct {
	mu         sync.Mutex
	respuestas []respuesta
	llamadas   int
}

func (p *publicacionEnMemoria) publicar(context.Context) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.llamadas++
	if len(p.respuestas) == 0 {
		return 0, nil
	}
	r := p.respuestas[0]
	p.respuestas = p.respuestas[1:]
	return r.publicados, r.err
}

func (p *publicacionEnMemoria) cantidadDeLlamadas() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.llamadas
}

const espera = time.Second

// arrancar corre el trabajador en su propia goroutine y entrega su resultado cuando termina.
func arrancar(ctx context.Context, publicacion *publicacionEnMemoria) <-chan error {
	terminado := make(chan error, 1)
	go func() { terminado <- trabajar(ctx, publicacion.publicar, espera) }()
	return terminado
}

func TestTrabajar(t *testing.T) {
	t.Run("sigue publicando sin esperar mientras haya pendientes", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			publicacion := &publicacionEnMemoria{respuestas: []respuesta{{publicados: 10}, {publicados: 4}}}
			ctx, cancelar := context.WithCancel(t.Context())
			defer cancelar()
			arrancar(ctx, publicacion)

			synctest.Wait()

			if llamadas := publicacion.cantidadDeLlamadas(); llamadas != 3 {
				t.Errorf("vueltas sin esperar = %d, quiere 3: dos con eventos y una que no encuentra más", llamadas)
			}
		})
	})

	t.Run("sin pendientes espera antes de volver a mirar", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			publicacion := &publicacionEnMemoria{}
			ctx, cancelar := context.WithCancel(t.Context())
			defer cancelar()
			arrancar(ctx, publicacion)
			synctest.Wait()

			time.Sleep(espera)
			synctest.Wait()

			if llamadas := publicacion.cantidadDeLlamadas(); llamadas != 2 {
				t.Errorf("vueltas después de una espera = %d, quiere 2", llamadas)
			}
		})
	})

	t.Run("si falla, espera y vuelve a intentar sin detenerse", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			publicacion := &publicacionEnMemoria{respuestas: []respuesta{{err: errors.New("SNS no responde")}, {publicados: 1}}}
			ctx, cancelar := context.WithCancel(t.Context())
			defer cancelar()
			arrancar(ctx, publicacion)
			synctest.Wait()
			if llamadas := publicacion.cantidadDeLlamadas(); llamadas != 1 {
				t.Fatalf("vueltas antes de la espera = %d, quiere 1: tras un error no se reintenta al instante", llamadas)
			}

			time.Sleep(espera)
			synctest.Wait()

			if llamadas := publicacion.cantidadDeLlamadas(); llamadas != 3 {
				t.Errorf("vueltas después de la espera = %d, quiere 3: el reintento publica y mira si quedan", llamadas)
			}
		})
	})

	t.Run("termina sin error cuando ECS lo detiene", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancelar := context.WithCancel(t.Context())
			terminado := arrancar(ctx, &publicacionEnMemoria{})
			synctest.Wait()

			cancelar()

			if err := <-terminado; err != nil {
				t.Errorf("trabajar() al detenerse = %v, quiere nil", err)
			}
		})
	})
}

func TestRepetir(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancelar := context.WithTimeout(t.Context(), 40*time.Second)
		defer cancelar()
		var veces int

		repetir(ctx, 15*time.Second, func(context.Context) error {
			veces++
			return errors.New("la base no responde")
		})

		if veces != 3 {
			t.Errorf("la tarea corrió %d veces en 40 segundos, quiere 3 aunque falle", veces)
		}
	})
}
