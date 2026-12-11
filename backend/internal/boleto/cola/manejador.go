// Package cola atiende las ventas confirmadas que llegan por la cola FIFO de boletos.
package cola

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/aws/aws-lambda-go/events"

	eventos "github.com/andr2116d/puriy/backend/internal/eventos/cola"
	"github.com/andr2116d/puriy/backend/internal/fifo"
)

type Generador interface {
	Generar(ctx context.Context, ventaID string) error
}

type Manejador struct {
	generador Generador
}

func NuevoManejador(generador Generador) *Manejador {
	return &Manejador{generador: generador}
}

// Manejar genera los boletos de cada venta y devuelve solo los mensajes que fallaron, para que SQS
// repita esos. Tras el quinto intento, la cola los pasa a su cola de errores, que tiene una alarma.
func (m *Manejador) Manejar(ctx context.Context, lote events.SQSEvent) (events.SQSEventResponse, error) {
	return fifo.Procesar(ctx, lote, m.atender), nil
}

func (m *Manejador) atender(ctx context.Context, mensaje events.SQSMessage) error {
	if tipo := eventos.Tipo(mensaje); tipo != "VentaConfirmada" {
		slog.InfoContext(ctx, "evento de ventas que no lleva boleto", "tipo", tipo, "mensaje", mensaje.MessageId)
		return nil
	}
	var venta struct {
		VentaID string `json:"ventaId"`
	}
	if err := json.Unmarshal([]byte(mensaje.Body), &venta); err != nil {
		return err
	}
	if venta.VentaID == "" {
		return errors.New("el evento no dice de qué venta es")
	}
	return m.generador.Generar(ctx, venta.VentaID)
}
