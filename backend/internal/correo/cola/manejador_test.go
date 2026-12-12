package cola_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/correo/cola"
)

type envioFalso struct {
	fallar   map[string]bool
	enviadas []string
	anuladas []string
}

func (e *envioFalso) AvisarAnulacion(_ context.Context, ventaID string) error {
	e.anuladas = append(e.anuladas, ventaID)
	if e.fallar[ventaID] {
		return errors.New("SES no responde")
	}
	return nil
}

func (e *envioFalso) Enviar(_ context.Context, ventaID string) error {
	e.enviadas = append(e.enviadas, ventaID)
	if e.fallar[ventaID] {
		return errors.New("SES no responde")
	}
	return nil
}

func mensaje(id, grupo, tipo, cuerpo string) events.SQSMessage {
	return events.SQSMessage{
		MessageId: id, Body: cuerpo,
		Attributes:        map[string]string{"MessageGroupId": grupo},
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

func manejar(t *testing.T, envio *envioFalso, mensajes ...events.SQSMessage) events.SQSEventResponse {
	t.Helper()
	respuesta, err := cola.NuevoManejador(envio).Manejar(t.Context(), events.SQSEvent{Records: mensajes})
	if err != nil {
		t.Fatalf("Manejar() = %v", err)
	}
	return respuesta
}

func TestManejar(t *testing.T) {
	t.Run("los boletos listos y el comprobante emitido piden el correo de su venta", func(t *testing.T) {
		envio := &envioFalso{}

		respuesta := manejar(t, envio,
			mensaje("m1", "v1", "BoletoGenerado", `{"ventaId":"v1","boletos":[{"asiento":14,"clave":"boletos/v1/14.pdf"}]}`),
			mensaje("m2", "v1", "ComprobanteEmitido", `{"ventaId":"v1","tipo":"boleta","pdf":"ventas/v1/B001-1.pdf"}`),
			mensaje("m3", "v2", "ComprobanteEmitido", `{"ventaId":"v2","tipo":"factura","pdf":"ventas/v2/F001-1.pdf"}`),
		)

		if len(respuesta.BatchItemFailures) != 0 {
			t.Errorf("fallidos = %v, quiere ninguno", fallidos(respuesta))
		}
		if diff := cmp.Diff([]string{"v1", "v1", "v2"}, envio.enviadas); diff != "" {
			t.Errorf("enviadas (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("una nota de crédito pide el correo de la anulación y no el de la compra", func(t *testing.T) {
		envio := &envioFalso{fallar: map[string]bool{"v2": true}}

		respuesta := manejar(t, envio,
			mensaje("m1", "v1", "ComprobanteEmitido", `{"ventaId":"v1","tipo":"nota_credito"}`),
			mensaje("m2", "v2", "ComprobanteEmitido", `{"ventaId":"v2","tipo":"nota_credito"}`),
		)

		if diff := cmp.Diff([]string{"v1", "v2"}, envio.anuladas); diff != "" || len(envio.enviadas) != 0 {
			t.Errorf("enviadas %v, anuladas (-quiere +obtenido):\n%s", envio.enviadas, diff)
		}
		if diff := cmp.Diff([]string{"m2"}, fallidos(respuesta)); diff != "" {
			t.Errorf("fallidos (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("otro evento de ventas no lleva correo", func(t *testing.T) {
		envio := &envioFalso{}

		respuesta := manejar(t, envio, mensaje("m1", "v1", "VentaConfirmada", `{"ventaId":"v1"}`))

		if len(respuesta.BatchItemFailures) != 0 || len(envio.enviadas) != 0 {
			t.Errorf("fallidos %v, enviadas %v; quiere ninguno", fallidos(respuesta), envio.enviadas)
		}
	})

	t.Run("si falla una venta, la cola repite ese mensaje y los siguientes de la misma venta", func(t *testing.T) {
		envio := &envioFalso{fallar: map[string]bool{"v1": true}}

		respuesta := manejar(t, envio,
			mensaje("m1", "v1", "BoletoGenerado", `{"ventaId":"v1"}`),
			mensaje("m2", "v2", "BoletoGenerado", `{"ventaId":"v2"}`),
			mensaje("m3", "v1", "ComprobanteEmitido", `{"ventaId":"v1","tipo":"boleta"}`),
		)

		if diff := cmp.Diff([]string{"m1", "m3"}, fallidos(respuesta)); diff != "" {
			t.Errorf("fallidos (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("un evento sin venta se repite hasta la cola de errores", func(t *testing.T) {
		envio := &envioFalso{}

		respuesta := manejar(t, envio, mensaje("m1", "v1", "BoletoGenerado", `{"boletos":[]}`), mensaje("m2", "v2", "BoletoGenerado", `no es json`))

		if diff := cmp.Diff([]string{"m1", "m2"}, fallidos(respuesta)); diff != "" {
			t.Errorf("fallidos (-quiere +obtenido):\n%s", diff)
		}
	})
}
