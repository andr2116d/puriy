package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
)

type conciliacionFalsa struct {
	atrasados int
	err       error
}

func (c conciliacionFalsa) Conciliar(context.Context) (int, error) {
	return c.atrasados, c.err
}

func registroDe(t *testing.T, salida *bytes.Buffer) map[string]any {
	t.Helper()
	var registro map[string]any
	if err := json.Unmarshal(salida.Bytes(), &registro); err != nil {
		t.Fatalf("el registro no es JSON: %v", err)
	}
	return registro
}

func TestManejar(t *testing.T) {
	t.Run("registra cuántos pagos siguen sin resolver pasado el plazo", func(t *testing.T) {
		var salida bytes.Buffer
		m := manejador{conciliacion: conciliacionFalsa{atrasados: 2}, registro: slog.New(slog.NewJSONHandler(&salida, nil))}

		if err := m.Manejar(t.Context()); err != nil {
			t.Fatalf("Manejar() = %v", err)
		}
		if registro := registroDe(t, &salida); registro["msg"] != "conciliación terminada" || registro["atrasados"] != float64(2) {
			t.Errorf("registro = %v, quiere la conciliación terminada con 2 atrasados", registro)
		}
	})

	t.Run("si algún pago falla, igual registra los atrasados y devuelve el error", func(t *testing.T) {
		var salida bytes.Buffer
		m := manejador{conciliacion: conciliacionFalsa{atrasados: 1, err: errors.New("la pasarela no responde")}, registro: slog.New(slog.NewJSONHandler(&salida, nil))}

		if err := m.Manejar(t.Context()); err == nil {
			t.Error("Manejar() = nil, quiere el error para que la alarma de errores lo vea")
		}
		if registro := registroDe(t, &salida); registro["atrasados"] != float64(1) {
			t.Errorf("registro = %v, quiere 1 atrasado", registro)
		}
	})
}
