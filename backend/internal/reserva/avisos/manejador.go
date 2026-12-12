// Package avisos atiende los avisos de la pasarela de pagos que llegan por la cola FIFO.
package avisos

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/aws/aws-lambda-go/events"

	"github.com/andr2116d/puriy/backend/internal/fifo"
)

type Conciliacion interface {
	Resolver(ctx context.Context, pagoID string) error
}

type Manejador struct {
	conciliacion Conciliacion
}

func NuevoManejador(conciliacion Conciliacion) *Manejador {
	return &Manejador{conciliacion: conciliacion}
}

// Manejar resuelve el pago de cada aviso y devuelve solo los que fallaron, para que SQS los repita.
// Tras un fallo, los siguientes de la misma compra esperan: un aviso nuevo no se adelanta a uno
// que todavía no se atendió. Tras el quinto intento, la cola los pasa a su cola de errores.
func (m *Manejador) Manejar(ctx context.Context, lote events.SQSEvent) (events.SQSEventResponse, error) {
	return fifo.Procesar(ctx, lote, m.atender), nil
}

// Un aviso sin pago se descarta: repetirlo no lo arregla, y si el pago existe la conciliación lo
// resuelve igual en su próxima vuelta.
func (m *Manejador) atender(ctx context.Context, mensaje events.SQSMessage) error {
	var aviso struct {
		Aviso string `json:"aviso"`
		Pago  string `json:"pago"`
	}
	if err := json.Unmarshal([]byte(mensaje.Body), &aviso); err != nil || aviso.Pago == "" {
		slog.WarnContext(ctx, "aviso de pago sin pago; se descarta", "mensaje", mensaje.MessageId)
		return nil
	}
	return m.conciliacion.Resolver(ctx, aviso.Pago)
}
