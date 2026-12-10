// Package cola atiende los eventos de ventas que llegan por la cola FIFO de comprobantes.
package cola

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/aws/aws-lambda-go/events"
)

const (
	esperaInicial = 30 * time.Second
	// esperaMaxima es lo más que SQS deja oculto un mensaje.
	esperaMaxima = 12 * time.Hour
)

type Emisor interface {
	Emitir(ctx context.Context, ventaID string) error
	Anular(ctx context.Context, ventaID, motivo string) error
}

// Postergador oculta un mensaje fallido el tiempo dado antes de que SQS lo entregue otra vez.
type Postergador interface {
	Postergar(ctx context.Context, recibo string, espera time.Duration) error
}

type Manejador struct {
	emisor      Emisor
	postergador Postergador
}

func NuevoManejador(emisor Emisor, postergador Postergador) *Manejador {
	return &Manejador{emisor: emisor, postergador: postergador}
}

// Espera duplica el tiempo con cada intento: 30 s, 1 min, 2 min, 4 min… Así un proveedor caído no
// recibe la misma venta seguida, y las ventas esperan en la cola mientras SUNAT vuelve.
func Espera(intento int) time.Duration {
	espera := esperaInicial
	for range max(intento-1, 0) {
		espera *= 2
		if espera >= esperaMaxima {
			return esperaMaxima
		}
	}
	return espera
}

// Manejar devuelve solo los mensajes que fallaron, para que SQS repita esos. Tras el quinto intento
// la cola los pasa a su cola de errores, que tiene una alarma.
func (m *Manejador) Manejar(ctx context.Context, lote events.SQSEvent) (events.SQSEventResponse, error) {
	var respuesta events.SQSEventResponse
	detenidos := make(map[string]bool)
	for _, mensaje := range lote.Records {
		grupo := mensaje.Attributes["MessageGroupId"]
		// Tras un fallo, los siguientes de la misma venta esperan: una anulación no se adelanta a
		// su comprobante.
		if !detenidos[grupo] {
			err := m.atender(ctx, mensaje)
			if err == nil {
				continue
			}
			detenidos[grupo] = true
			m.postergar(ctx, mensaje, err)
		}
		respuesta.BatchItemFailures = append(respuesta.BatchItemFailures, events.SQSBatchItemFailure{ItemIdentifier: mensaje.MessageId})
	}
	return respuesta, nil
}

func (m *Manejador) atender(ctx context.Context, mensaje events.SQSMessage) error {
	var evento struct {
		VentaID string `json:"ventaId"`
		Motivo  string `json:"motivo"`
	}
	if err := json.Unmarshal([]byte(mensaje.Body), &evento); err != nil {
		return err
	}
	if evento.VentaID == "" {
		return errors.New("el evento no dice de qué venta es")
	}
	switch tipo := tipoDe(mensaje); tipo {
	case "VentaConfirmada":
		return m.emisor.Emitir(ctx, evento.VentaID)
	case "VentaAnulada":
		return m.emisor.Anular(ctx, evento.VentaID, evento.Motivo)
	default:
		slog.InfoContext(ctx, "evento de ventas que no lleva comprobante", "tipo", tipo, "mensaje", mensaje.MessageId)
		return nil
	}
}

func (m *Manejador) postergar(ctx context.Context, mensaje events.SQSMessage, causa error) {
	intento, _ := strconv.Atoi(mensaje.Attributes["ApproximateReceiveCount"])
	espera := Espera(intento)
	slog.ErrorContext(ctx, "falló el comprobante de una venta", "mensaje", mensaje.MessageId, "intento", intento, "reintento_en", espera.String(), "error", causa)
	// Si no se puede postergar, SQS lo repite al vencer su visibilidad: se pierde la espera, no el
	// mensaje.
	if err := m.postergador.Postergar(ctx, mensaje.ReceiptHandle, espera); err != nil {
		slog.ErrorContext(ctx, "no se pudo postergar el reintento", "mensaje", mensaje.MessageId, "error", err)
	}
}

func tipoDe(mensaje events.SQSMessage) string {
	atributo, ok := mensaje.MessageAttributes["tipo"]
	if !ok || atributo.StringValue == nil {
		return ""
	}
	return *atributo.StringValue
}
