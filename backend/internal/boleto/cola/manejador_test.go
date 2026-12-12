package cola_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/boleto/cola"
)

type generadorFalso struct {
	fallar    map[string]bool
	generadas []string
}

func (g *generadorFalso) Generar(_ context.Context, ventaID string) error {
	g.generadas = append(g.generadas, ventaID)
	if g.fallar[ventaID] {
		return errors.New("KMS no responde")
	}
	return nil
}

func mensaje(id, tipo, cuerpo string) events.SQSMessage {
	return events.SQSMessage{
		MessageId: id, Body: cuerpo,
		Attributes:        map[string]string{"MessageGroupId": id},
		MessageAttributes: map[string]events.SQSMessageAttribute{"tipo": {StringValue: &tipo, DataType: "String"}},
	}
}

func fallidos(r events.SQSEventResponse) []string {
	var ids []string
	for _, f := range r.BatchItemFailures {
		ids = append(ids, f.ItemIdentifier)
	}
	return ids
}

func TestManejar(t *testing.T) {
	t.Run("genera los boletos de cada venta confirmada", func(t *testing.T) {
		generador := &generadorFalso{}
		lote := events.SQSEvent{Records: []events.SQSMessage{
			mensaje("m1", "VentaConfirmada", `{"ventaId":"v1","codigo":"K7Q2MP"}`),
			mensaje("m2", "VentaConfirmada", `{"ventaId":"v2"}`),
		}}
		respuesta, err := cola.NuevoManejador(generador).Manejar(t.Context(), lote)
		if err != nil || len(respuesta.BatchItemFailures) != 0 {
			t.Fatalf("Manejar() = (%v, %v)", respuesta, err)
		}
		if diff := cmp.Diff([]string{"v1", "v2"}, generador.generadas); diff != "" {
			t.Errorf("generadas (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("otro evento de ventas no lleva boleto", func(t *testing.T) {
		generador := &generadorFalso{}
		lote := events.SQSEvent{Records: []events.SQSMessage{mensaje("m1", "VentaAnulada", `{"ventaId":"v1"}`)}}
		respuesta, _ := cola.NuevoManejador(generador).Manejar(t.Context(), lote)
		if len(generador.generadas) != 0 || len(respuesta.BatchItemFailures) != 0 {
			t.Errorf("generadas = %v, fallidos = %v; quiere ninguno", generador.generadas, fallidos(respuesta))
		}
	})

	t.Run("devuelve solo lo que falló, y un mensaje que no se entiende", func(t *testing.T) {
		generador := &generadorFalso{fallar: map[string]bool{"v2": true}}
		lote := events.SQSEvent{Records: []events.SQSMessage{
			mensaje("m1", "VentaConfirmada", `{"ventaId":"v1"}`),
			mensaje("m2", "VentaConfirmada", `{"ventaId":"v2"}`),
			mensaje("m3", "VentaConfirmada", `{"codigo":"sin venta"}`),
			mensaje("m4", "VentaConfirmada", `no es json`),
		}}
		respuesta, _ := cola.NuevoManejador(generador).Manejar(t.Context(), lote)
		if diff := cmp.Diff([]string{"m2", "m3", "m4"}, fallidos(respuesta)); diff != "" {
			t.Errorf("fallidos (-quiere +obtenido):\n%s", diff)
		}
	})
}
