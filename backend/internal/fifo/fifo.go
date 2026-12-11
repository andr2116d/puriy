// Package fifo atiende los lotes de una cola SQS FIFO que llegan a una Lambda.
package fifo

import (
	"context"
	"log/slog"

	"github.com/aws/aws-lambda-go/events"
)

// Procesar atiende cada mensaje del lote y devuelve solo los que fallaron, para que SQS repita esos.
// Tras un fallo, los siguientes del mismo grupo vuelven sin atenderse, así no se adelantan a uno que
// todavía no se resolvió.
func Procesar(ctx context.Context, lote events.SQSEvent, atender func(context.Context, events.SQSMessage) error) events.SQSEventResponse {
	var respuesta events.SQSEventResponse
	detenidos := make(map[string]bool)
	for _, mensaje := range lote.Records {
		grupo := mensaje.Attributes["MessageGroupId"]
		if !detenidos[grupo] {
			err := atender(ctx, mensaje)
			if err == nil {
				continue
			}
			slog.ErrorContext(ctx, "falló un mensaje de la cola", "mensaje", mensaje.MessageId, "grupo", grupo, "error", err)
			detenidos[grupo] = true
		}
		respuesta.BatchItemFailures = append(respuesta.BatchItemFailures, events.SQSBatchItemFailure{ItemIdentifier: mensaje.MessageId})
	}
	return respuesta
}
