package main

import (
	"context"
	"errors"
	"testing"
)

type cierreFalso struct {
	err      error
	llamadas int
}

func (c *cierreFalso) CerrarVencidos(context.Context) error {
	c.llamadas++
	return c.err
}

func TestManejar(t *testing.T) {
	t.Run("cada invocación del horario cierra las salidas vencidas", func(t *testing.T) {
		cierre := &cierreFalso{}

		if err := (manejador{cierre: cierre}).Manejar(t.Context()); err != nil {
			t.Fatalf("Manejar() = %v", err)
		}
		if cierre.llamadas != 1 {
			t.Errorf("CerrarVencidos() se llamó %d veces, quiere 1", cierre.llamadas)
		}
	})

	t.Run("si algo falla devuelve el error para la alarma de la función", func(t *testing.T) {
		causa := errors.New("S3 no responde")

		if err := (manejador{cierre: &cierreFalso{err: causa}}).Manejar(t.Context()); !errors.Is(err, causa) {
			t.Errorf("Manejar() = %v, quiere %v", err, causa)
		}
	})
}
