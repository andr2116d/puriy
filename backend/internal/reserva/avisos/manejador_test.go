package avisos_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/avisos"
)

type conciliacionFalsa struct {
	fallan    map[string]error
	resueltos []string
}

func (c *conciliacionFalsa) Resolver(_ context.Context, pagoID string) error {
	if err := c.fallan[pagoID]; err != nil {
		return err
	}
	c.resueltos = append(c.resueltos, pagoID)
	return nil
}

func aviso(id, compra, cuerpo string) events.SQSMessage {
	return events.SQSMessage{MessageId: id, Body: cuerpo, Attributes: map[string]string{"MessageGroupId": compra}}
}

func TestManejarAvisos(t *testing.T) {
	t.Run("resuelve el pago de cada aviso", func(t *testing.T) {
		conciliacion := &conciliacionFalsa{}
		lote := events.SQSEvent{Records: []events.SQSMessage{
			aviso("m1", "c1", `{"aviso":"evt_1","pago":"p1"}`),
			aviso("m2", "c2", `{"aviso":"evt_2","pago":"p2"}`),
		}}

		respuesta, err := avisos.NuevoManejador(conciliacion).Manejar(t.Context(), lote)

		if err != nil || len(respuesta.BatchItemFailures) != 0 {
			t.Errorf("Manejar() = (%v, %v), quiere todos atendidos", respuesta.BatchItemFailures, err)
		}
		if diff := cmp.Diff([]string{"p1", "p2"}, conciliacion.resueltos); diff != "" {
			t.Errorf("resueltos (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("un aviso que falla vuelve a la cola con los que siguen de su compra", func(t *testing.T) {
		conciliacion := &conciliacionFalsa{fallan: map[string]error{"p1": errors.New("la pasarela no responde")}}
		lote := events.SQSEvent{Records: []events.SQSMessage{
			aviso("m1", "c1", `{"aviso":"evt_1","pago":"p1"}`),
			aviso("m2", "c1", `{"aviso":"evt_2","pago":"p1"}`),
			aviso("m3", "c2", `{"aviso":"evt_3","pago":"p3"}`),
		}}

		respuesta, _ := avisos.NuevoManejador(conciliacion).Manejar(t.Context(), lote)

		fallidos := []string{}
		for _, f := range respuesta.BatchItemFailures {
			fallidos = append(fallidos, f.ItemIdentifier)
		}
		if diff := cmp.Diff([]string{"m1", "m2"}, fallidos); diff != "" {
			t.Errorf("fallidos (-quiere +obtenido):\n%s", diff)
		}
		if diff := cmp.Diff([]string{"p3"}, conciliacion.resueltos); diff != "" {
			t.Errorf("resueltos (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("un aviso sin pago no se repite, porque repetirlo no lo arregla", func(t *testing.T) {
		conciliacion := &conciliacionFalsa{}
		lote := events.SQSEvent{Records: []events.SQSMessage{
			aviso("m1", "c1", `{"aviso":"evt_1","pago":""}`),
			aviso("m2", "c2", `no es json`),
		}}

		respuesta, err := avisos.NuevoManejador(conciliacion).Manejar(t.Context(), lote)

		if err != nil || len(respuesta.BatchItemFailures) != 0 || len(conciliacion.resueltos) != 0 {
			t.Errorf("Manejar() = (%v, %v) con resueltos %v, quiere descartarlos sin resolver nada", respuesta.BatchItemFailures, err, conciliacion.resueltos)
		}
	})
}
