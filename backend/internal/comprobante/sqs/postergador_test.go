package sqs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/andr2116d/puriy/backend/internal/comprobante/cola"
	"github.com/andr2116d/puriy/backend/internal/comprobante/sqs"
)

var _ cola.Postergador = (*sqs.Postergador)(nil)

type clienteFalso struct {
	err         error
	url, recibo string
	segundos    int32
}

func (c *clienteFalso) ChangeMessageVisibility(_ context.Context, p *awssqs.ChangeMessageVisibilityInput, _ ...func(*awssqs.Options)) (*awssqs.ChangeMessageVisibilityOutput, error) {
	c.url, c.recibo, c.segundos = aws.ToString(p.QueueUrl), aws.ToString(p.ReceiptHandle), p.VisibilityTimeout
	return &awssqs.ChangeMessageVisibilityOutput{}, c.err
}

func TestPostergador(t *testing.T) {
	cliente := &clienteFalso{}
	postergador := sqs.NuevoPostergador(cliente, "https://sqs.us-east-1.amazonaws.com/1/emitir-comprobante.fifo")

	err := postergador.Postergar(t.Context(), "recibo-1", 2*time.Minute)

	if err != nil || cliente.url != "https://sqs.us-east-1.amazonaws.com/1/emitir-comprobante.fifo" || cliente.recibo != "recibo-1" || cliente.segundos != 120 {
		t.Errorf("Postergar() = %v; pidió %+v", err, cliente)
	}

	cliente.err = errors.New("SQS no responde")
	if err := postergador.Postergar(t.Context(), "recibo-1", time.Minute); err == nil {
		t.Error("Postergar() con SQS caído = nil, quiere un error")
	}
}
