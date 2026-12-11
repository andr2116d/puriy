package main

import (
	"context"
	"errors"
	"testing"
)

type generadorFalso struct {
	err      error
	salida   int64
	llamadas int
}

func (g *generadorFalso) Generar(_ context.Context, salida int64) error {
	g.llamadas++
	g.salida = salida
	return g.err
}

func TestManejar(t *testing.T) {
	casos := []struct {
		nombre    string
		evento    Evento
		generador *generadorFalso
		hayFallo  bool
		llamadas  int
	}{
		{"con la salida", Evento{SalidaID: "7"}, &generadorFalso{}, false, 1},
		{"sin la salida", Evento{}, &generadorFalso{}, true, 0},
		{"con la salida en blanco", Evento{SalidaID: "   "}, &generadorFalso{}, true, 0},
		{"con una salida que no es un número", Evento{SalidaID: "salida-1"}, &generadorFalso{}, true, 0},
		{"si no puede generarlo devuelve el error para que el horario reintente", Evento{SalidaID: "7"}, &generadorFalso{err: errors.New("S3 no responde")}, true, 1},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := manejador{generador: c.generador}.Manejar(t.Context(), c.evento)

			if (err != nil) != c.hayFallo || c.generador.llamadas != c.llamadas {
				t.Errorf("Manejar(%+v) error = %v, generó %d veces; quiere error: %t y %d", c.evento, err, c.generador.llamadas, c.hayFallo, c.llamadas)
			}
		})
	}

	t.Run("genera el manifiesto de la salida del evento", func(t *testing.T) {
		generador := &generadorFalso{}

		if err := (manejador{generador: generador}).Manejar(t.Context(), Evento{SalidaID: "42"}); err != nil {
			t.Fatalf("Manejar() = %v", err)
		}

		if generador.salida != 42 {
			t.Errorf("generó la salida %d, quiere 42", generador.salida)
		}
	})
}
