package main

import (
	"testing"
)

func TestManejar(t *testing.T) {
	casos := []struct {
		nombre   string
		evento   Evento
		hayFallo bool
	}{
		{"con la salida", Evento{SalidaID: "salida-1"}, false},
		{"sin la salida", Evento{}, true},
		{"con la salida en blanco", Evento{SalidaID: "   "}, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := Manejar(t.Context(), c.evento)
			if (err != nil) != c.hayFallo {
				t.Errorf("Manejar(%+v) error = %v, quiere error: %t", c.evento, err, c.hayFallo)
			}
		})
	}
}
