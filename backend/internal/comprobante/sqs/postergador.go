// Package sqs posterga en la cola el reintento de un comprobante que falló.
package sqs

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
)

// Cliente es la parte del cliente de SQS que usa el postergador.
type Cliente interface {
	ChangeMessageVisibility(ctx context.Context, pedido *awssqs.ChangeMessageVisibilityInput, opciones ...func(*awssqs.Options)) (*awssqs.ChangeMessageVisibilityOutput, error)
}

type Postergador struct {
	cliente Cliente
	url     string
}

func NuevoPostergador(cliente Cliente, url string) *Postergador {
	return &Postergador{cliente: cliente, url: url}
}

// Postergar deja el mensaje oculto la espera dada: SQS lo vuelve a entregar recién después.
func (p *Postergador) Postergar(ctx context.Context, recibo string, espera time.Duration) error {
	_, err := p.cliente.ChangeMessageVisibility(ctx, &awssqs.ChangeMessageVisibilityInput{
		QueueUrl:          aws.String(p.url),
		ReceiptHandle:     aws.String(recibo),
		VisibilityTimeout: int32(espera / time.Second),
	})
	if err != nil {
		return fmt.Errorf("postergar el mensaje en %s: %w", p.url, err)
	}
	return nil
}
