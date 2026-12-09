// Package sns publica los eventos en temas SNS FIFO, uno por cada clase de evento.
package sns

import (
	"context"
	"errors"
	"fmt"
	"maps"

	"github.com/aws/aws-sdk-go-v2/aws"
	awssns "github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/aws/aws-sdk-go-v2/service/sns/types"

	"github.com/andr2116d/puriy/backend/internal/eventos/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/eventos/dominio"
)

// ErrTemaDesconocido indica un evento de una clase que no tiene tema configurado en este entorno.
var ErrTemaDesconocido = errors.New("tema de eventos sin configurar")

// Cliente es la parte del cliente de SNS que usa el publicador.
type Cliente interface {
	Publish(ctx context.Context, pedido *awssns.PublishInput, opciones ...func(*awssns.Options)) (*awssns.PublishOutput, error)
}

// Publicador envía cada evento al tema de su clase.
type Publicador struct {
	cliente Cliente
	temas   map[string]string
}

var _ aplicacion.Publicador = (*Publicador)(nil)

// NuevoPublicador recibe el ARN del tema de cada clase de evento, como ventas o salidas.
func NuevoPublicador(cliente Cliente, temas map[string]string) *Publicador {
	return &Publicador{cliente: cliente, temas: maps.Clone(temas)}
}

// Publicar envía el evento con su compra como grupo, para que llegue en orden, y su ID como
// deduplicación, para que SNS descarte el mismo evento si se publica dos veces. Cada cola elige
// qué tipos recibe con el atributo tipo.
func (p *Publicador) Publicar(ctx context.Context, guardado dominio.Guardado) error {
	evento := guardado.Evento
	tema, ok := p.temas[evento.Tema()]
	if !ok {
		return fmt.Errorf("%w: %s", ErrTemaDesconocido, evento.Tema())
	}
	_, err := p.cliente.Publish(ctx, &awssns.PublishInput{
		TopicArn:               aws.String(tema),
		Message:                aws.String(string(evento.Datos())),
		MessageGroupId:         aws.String(evento.Grupo()),
		MessageDeduplicationId: aws.String(guardado.ID),
		MessageAttributes: map[string]types.MessageAttributeValue{
			"tipo": {DataType: aws.String("String"), StringValue: aws.String(evento.Tipo())},
		},
	})
	if err != nil {
		return fmt.Errorf("publicar %s en %s: %w", evento.Tipo(), evento.Tema(), err)
	}
	return nil
}
