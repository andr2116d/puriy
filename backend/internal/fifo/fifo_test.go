package fifo_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/fifo"
)

func mensaje(id, grupo string) events.SQSMessage {
	return events.SQSMessage{MessageId: id, Attributes: map[string]string{"MessageGroupId": grupo}}
}

func TestProcesar(t *testing.T) {
	lote := events.SQSEvent{Records: []events.SQSMessage{
		mensaje("m1", "a"), mensaje("m2", "a"), mensaje("m3", "b"), mensaje("m4", "a"), mensaje("m5", "c"),
	}}
	var atendidos []string
	atender := func(_ context.Context, m events.SQSMessage) error {
		atendidos = append(atendidos, m.MessageId)
		if m.MessageId == "m2" || m.MessageId == "m5" {
			return errors.New("no se pudo")
		}
		return nil
	}

	respuesta := fifo.Procesar(t.Context(), lote, atender)

	if diff := cmp.Diff([]string{"m1", "m2", "m3", "m5"}, atendidos); diff != "" {
		t.Errorf("atendidos (-quiere +obtenido):\n%s", diff)
	}
	var fallidos []string
	for _, f := range respuesta.BatchItemFailures {
		fallidos = append(fallidos, f.ItemIdentifier)
	}
	if diff := cmp.Diff([]string{"m2", "m4", "m5"}, fallidos); diff != "" {
		t.Errorf("fallidos (-quiere +obtenido):\n%s: tras un fallo, los siguientes del mismo grupo vuelven sin atenderse", diff)
	}
}

func TestProcesarSinFallos(t *testing.T) {
	lote := events.SQSEvent{Records: []events.SQSMessage{mensaje("m1", "a"), mensaje("m2", "b")}}

	respuesta := fifo.Procesar(t.Context(), lote, func(context.Context, events.SQSMessage) error { return nil })

	if len(respuesta.BatchItemFailures) != 0 {
		t.Errorf("fallidos = %v, quiere ninguno", respuesta.BatchItemFailures)
	}
}
