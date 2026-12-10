package cola_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/comprobante/cola"
)

type emisorFalso struct {
	falla    string
	llamadas []string
}

func (e *emisorFalso) Emitir(_ context.Context, ventaID string) error {
	return e.anotar("emitir " + ventaID)
}

func (e *emisorFalso) Anular(_ context.Context, ventaID, motivo string) error {
	return e.anotar("anular " + ventaID + " por " + motivo)
}

func (e *emisorFalso) anotar(llamada string) error {
	e.llamadas = append(e.llamadas, llamada)
	if e.falla != "" && llamada == e.falla {
		return errors.New("el proveedor respondió 503")
	}
	return nil
}

type postergadorFalso struct {
	esperas map[string]time.Duration
}

func (p *postergadorFalso) Postergar(_ context.Context, recibo string, espera time.Duration) error {
	p.esperas[recibo] = espera
	return nil
}

func mensaje(id, tipo, cuerpo string, intento string) events.SQSMessage {
	return events.SQSMessage{
		MessageId: id, ReceiptHandle: "recibo-" + id, Body: cuerpo,
		Attributes:        map[string]string{"MessageGroupId": "grupo-" + id[:1], "ApproximateReceiveCount": intento},
		MessageAttributes: map[string]events.SQSMessageAttribute{"tipo": {DataType: "String", StringValue: &tipo}},
	}
}

func TestManejar(t *testing.T) {
	t.Run("emite cada venta confirmada y anula cada venta anulada", func(t *testing.T) {
		emisor := &emisorFalso{}
		manejador := cola.NuevoManejador(emisor, &postergadorFalso{esperas: map[string]time.Duration{}})

		respuesta, err := manejador.Manejar(t.Context(), events.SQSEvent{Records: []events.SQSMessage{
			mensaje("a1", "VentaConfirmada", `{"ventaId":"v-1","codigo":"ABC234"}`, "1"),
			mensaje("b1", "VentaAnulada", `{"ventaId":"v-2","motivo":"Anulación de la operación"}`, "1"),
			mensaje("c1", "VentaReprogramada", `{"ventaId":"v-3"}`, "1"),
		}})

		if err != nil || len(respuesta.BatchItemFailures) != 0 {
			t.Errorf("Manejar() = %v, %v; quiere todo procesado", respuesta, err)
		}
		quiere := []string{"emitir v-1", "anular v-2 por Anulación de la operación"}
		if diff := cmp.Diff(quiere, emisor.llamadas); diff != "" {
			t.Errorf("llamadas (-quiere +obtiene):\n%s", diff)
		}
	})

	t.Run("lo que falla vuelve a la cola cada vez más tarde y frena a los de su grupo", func(t *testing.T) {
		emisor := &emisorFalso{falla: "emitir v-1"}
		postergador := &postergadorFalso{esperas: map[string]time.Duration{}}
		manejador := cola.NuevoManejador(emisor, postergador)

		respuesta, err := manejador.Manejar(t.Context(), events.SQSEvent{Records: []events.SQSMessage{
			mensaje("a1", "VentaConfirmada", `{"ventaId":"v-1"}`, "3"),
			mensaje("a2", "VentaAnulada", `{"ventaId":"v-1","motivo":"x"}`, "1"),
			mensaje("b1", "VentaConfirmada", `{"ventaId":"v-2"}`, "1"),
			mensaje("c1", "VentaConfirmada", `no es JSON`, "1"),
			mensaje("d1", "VentaConfirmada", `{"codigo":"ABC234"}`, "1"),
		}})

		if err != nil {
			t.Fatalf("Manejar() = %v", err)
		}
		quiere := events.SQSEventResponse{BatchItemFailures: []events.SQSBatchItemFailure{{ItemIdentifier: "a1"}, {ItemIdentifier: "a2"}, {ItemIdentifier: "c1"}, {ItemIdentifier: "d1"}}}
		if diff := cmp.Diff(quiere, respuesta); diff != "" {
			t.Errorf("respuesta (-quiere +obtiene):\n%s", diff)
		}
		if diff := cmp.Diff([]string{"emitir v-1", "emitir v-2"}, emisor.llamadas); diff != "" {
			t.Errorf("llamadas (-quiere +obtiene):\n%s", diff)
		}
		if diff := cmp.Diff(map[string]time.Duration{"recibo-a1": 2 * time.Minute, "recibo-c1": 30 * time.Second, "recibo-d1": 30 * time.Second}, postergador.esperas); diff != "" {
			t.Errorf("esperas (-quiere +obtiene):\n%s", diff)
		}
	})
}

// CP04 en la Lambda: cada reintento espera el doble que el anterior.
func TestEspera(t *testing.T) {
	quiere := []time.Duration{30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute}
	for i, espera := range quiere {
		if obtenida := cola.Espera(i + 1); obtenida != espera {
			t.Errorf("Espera(%d) = %s, quiere %s", i+1, obtenida, espera)
		}
	}
	if obtenida := cola.Espera(0); obtenida != 30*time.Second {
		t.Errorf("Espera(0) = %s, quiere 30s", obtenida)
	}
}
