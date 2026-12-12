package cola_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/cola"
)

type publicadorEnMemoria struct {
	falla      int64
	publicados []int64
}

func (p *publicadorEnMemoria) Publicar(_ context.Context, salidaID int64, _ []byte) error {
	if salidaID == p.falla {
		return errors.New("AppSync no responde")
	}
	p.publicados = append(p.publicados, salidaID)
	return nil
}

func mensaje(id, grupo, cuerpo string) events.SQSMessage {
	return events.SQSMessage{MessageId: id, Body: cuerpo, Attributes: map[string]string{"MessageGroupId": grupo}}
}

func TestManejar(t *testing.T) {
	publicador := &publicadorEnMemoria{falla: 8}
	lote := events.SQSEvent{Records: []events.SQSMessage{
		mensaje("a", "salida-7", `{"salidaId":7}`),
		mensaje("b", "salida-8", `{"salidaId":8}`),
		mensaje("c", "salida-8", `{"salidaId":9}`),
		mensaje("d", "salida-9", `{"salidaId":9}`),
		mensaje("e", "salida-0", `no es JSON`),
	}}

	respuesta, err := cola.NuevoManejador(publicador).Manejar(t.Context(), lote)

	if err != nil {
		t.Fatalf("Manejar() = %v, quiere nil", err)
	}
	// Después de un fallo, los siguientes de la misma salida esperan para no llegar en desorden.
	quiere := []events.SQSBatchItemFailure{{ItemIdentifier: "b"}, {ItemIdentifier: "c"}, {ItemIdentifier: "e"}}
	if diff := cmp.Diff(quiere, respuesta.BatchItemFailures); diff != "" {
		t.Errorf("fallidos (-quiere +obtenido):\n%s", diff)
	}
	if diff := cmp.Diff([]int64{7, 9}, publicador.publicados); diff != "" {
		t.Errorf("publicados (-quiere +obtenido):\n%s", diff)
	}
}
