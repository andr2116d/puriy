// Package cola atiende los eventos de ventas que llegan por la cola FIFO del correo.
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

type Envio interface {
	Enviar(ctx context.Context, ventaID string) error
	AvisarAnulacion(ctx context.Context, ventaID string) error
}

type Manejador struct {
	envio Envio
}

func NuevoManejador(envio Envio) *Manejador {
	return &Manejador{envio: envio}
}

// Manejar pide el correo de cada venta y devuelve solo los mensajes que fallaron, para que SQS
// repita esos. Tras el quinto intento, la cola los pasa a su cola de errores, que tiene una alarma.
func (m *Manejador) Manejar(ctx context.Context, lote events.SQSEvent) (events.SQSEventResponse, error) {
	return fifo.Procesar(ctx, lote, m.atender), nil
}

func (m *Manejador) atender(ctx context.Context, mensaje events.SQSMessage) error {
	tipo := eventos.Tipo(mensaje)
	if tipo != "BoletoGenerado" && tipo != "ComprobanteEmitido" {
		slog.InfoContext(ctx, "evento de ventas que no lleva correo", "tipo", tipo, "mensaje", mensaje.MessageId)
		return nil
	}
	var evento struct {
		VentaID string `json:"ventaId"`
		Tipo    string `json:"tipo"`
	}
	if err := json.Unmarshal([]byte(mensaje.Body), &evento); err != nil {
		return err
	}
	if evento.VentaID == "" {
		return errors.New("el evento no dice de qué venta es")
	}
	// La nota de crédito sale al anular: con ella va el correo que avisa la anulación.
	if tipo == "ComprobanteEmitido" && evento.Tipo == "nota_credito" {
		return m.envio.AvisarAnulacion(ctx, evento.VentaID)
	}
	return m.envio.Enviar(ctx, evento.VentaID)
}
