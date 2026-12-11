package cola

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/aws/aws-lambda-go/events"

	eventos "github.com/andr2116d/puriy/backend/internal/eventos/cola"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

const cuentaConfirmada = "CuentaConfirmada"

type Vinculador interface {
	Vincular(ctx context.Context, cuenta dominio.CuentaConfirmada) (int, error)
}

// ManejadorDeCuentas atiende las cuentas que llegan por la cola vincular-compras.
type ManejadorDeCuentas struct {
	vinculador Vinculador
}

func NuevoManejadorDeCuentas(vinculador Vinculador) *ManejadorDeCuentas {
	return &ManejadorDeCuentas{vinculador: vinculador}
}

// Manejar devuelve solo los mensajes que fallaron, para que SQS repita esos. El mensaje trae el
// correo y el documento, por eso nunca se escribe en los logs.
func (m *ManejadorDeCuentas) Manejar(ctx context.Context, lote events.SQSEvent) (events.SQSEventResponse, error) {
	var respuesta events.SQSEventResponse
	for _, mensaje := range lote.Records {
		if err := m.atender(ctx, mensaje); err != nil {
			slog.ErrorContext(ctx, "falló pasar las compras sin cuenta a la cuenta", "mensaje", mensaje.MessageId, "error", err)
			respuesta.BatchItemFailures = append(respuesta.BatchItemFailures, events.SQSBatchItemFailure{ItemIdentifier: mensaje.MessageId})
		}
	}
	return respuesta, nil
}

func (m *ManejadorDeCuentas) atender(ctx context.Context, mensaje events.SQSMessage) error {
	if tipo := eventos.Tipo(mensaje); tipo != cuentaConfirmada {
		slog.InfoContext(ctx, "evento de cuentas que no pasa compras", "tipo", tipo, "mensaje", mensaje.MessageId)
		return nil
	}
	var evento struct {
		UsuarioID       string `json:"usuarioId"`
		Correo          string `json:"correo"`
		TipoDocumento   string `json:"tipoDocumento"`
		NumeroDocumento string `json:"numeroDocumento"`
	}
	if err := json.Unmarshal([]byte(mensaje.Body), &evento); err != nil {
		return err
	}
	pasadas, err := m.vinculador.Vincular(ctx, dominio.CuentaConfirmada(evento))
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "compras sin cuenta pasadas a la cuenta", "mensaje", mensaje.MessageId, "compras", pasadas)
	return nil
}
