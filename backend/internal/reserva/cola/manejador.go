// Package cola atiende los cambios de asientos que llegan por SQS.
package cola

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/aws/aws-lambda-go/events"

	"github.com/andr2116d/puriy/backend/internal/fifo"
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
	return fifo.Procesar(ctx, lote, m.publicar), nil
}

func (m *Manejador) publicar(ctx context.Context, mensaje events.SQSMessage) error {
	datos := []byte(mensaje.Body)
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
