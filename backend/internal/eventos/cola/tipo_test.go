package cola_test

import (
	"testing"

	"github.com/aws/aws-lambda-go/events"

	"github.com/andr2116d/puriy/backend/internal/eventos/cola"
)

func TestTipo(t *testing.T) {
	tipo := "VentaConfirmada"
	pruebas := []struct {
		nombre  string
		mensaje events.SQSMessage
		quiere  string
	}{
		{nombre: "con el atributo", mensaje: events.SQSMessage{MessageAttributes: map[string]events.SQSMessageAttribute{"tipo": {StringValue: &tipo}}}, quiere: "VentaConfirmada"},
		{nombre: "sin atributos", mensaje: events.SQSMessage{}},
		{nombre: "con el atributo vacío", mensaje: events.SQSMessage{MessageAttributes: map[string]events.SQSMessageAttribute{"tipo": {}}}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if obtenido := cola.Tipo(p.mensaje); obtenido != p.quiere {
				t.Errorf("Tipo() = %q, quiere %q", obtenido, p.quiere)
			}
		})
	}
}
