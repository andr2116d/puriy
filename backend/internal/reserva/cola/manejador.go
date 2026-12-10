// Package cola atiende los cambios de asientos que llegan por SQS.
package cola

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/aws/aws-lambda-go/events"
)

type Publicador interface {
	Publicar(ctx context.Context, salidaID int64, datos []byte) error
}

type Manejador struct {
	publicador Publicador
}

func NuevoManejador(publicador Publicador) *Manejador {
	return &Manejador{publicador: publicador}
}

// Manejar publica cada cambio y devuelve solo los que fallaron, para que SQS repita esos. Publicar
// dos veces el mismo cambio no hace daño, porque quien mira el mapa vuelve a consultarlo.
func (m *Manejador) Manejar(ctx context.Context, lote events.SQSEvent) (events.SQSEventResponse, error) {
	var respuesta events.SQSEventResponse
	detenidos := make(map[string]bool)
	for _, mensaje := range lote.Records {
		grupo := mensaje.Attributes["MessageGroupId"]
		// Tras un fallo, los siguientes de la misma salida esperan para no llegar en desorden.
		if !detenidos[grupo] {
			err := m.publicar(ctx, []byte(mensaje.Body))
			if err == nil {
				continue
			}
			slog.ErrorContext(ctx, "falló el aviso de un asiento", "mensaje", mensaje.MessageId, "error", err)
			detenidos[grupo] = true
		}
		respuesta.BatchItemFailures = append(respuesta.BatchItemFailures, events.SQSBatchItemFailure{ItemIdentifier: mensaje.MessageId})
	}
	return respuesta, nil
}

func (m *Manejador) publicar(ctx context.Context, datos []byte) error {
	var cambio struct {
		SalidaID int64 `json:"salidaId"`
	}
	if err := json.Unmarshal(datos, &cambio); err != nil {
		return err
	}
	if cambio.SalidaID <= 0 {
		return errors.New("el cambio no dice de qué salida es")
	}
	return m.publicador.Publicar(ctx, cambio.SalidaID, datos)
}
