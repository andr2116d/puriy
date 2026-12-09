package sns_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awssns "github.com/aws/aws-sdk-go-v2/service/sns"
	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/eventos/dominio"
	"github.com/andr2116d/puriy/backend/internal/eventos/sns"
)

type clienteEnMemoria struct {
	pedidos []*awssns.PublishInput
	err     error
}

func (c *clienteEnMemoria) Publish(_ context.Context, pedido *awssns.PublishInput, _ ...func(*awssns.Options)) (*awssns.PublishOutput, error) {
	c.pedidos = append(c.pedidos, pedido)
	if c.err != nil {
		return nil, c.err
	}
	return &awssns.PublishOutput{MessageId: aws.String("m-1")}, nil
}

const temaVentas = "arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-ventas.fifo"

func guardado(t *testing.T, tema string) dominio.Guardado {
	t.Helper()
	evento, err := dominio.Nuevo(tema, "VentaConfirmada", "compra-1", []byte(`{"compra":"compra-1"}`))
	if err != nil {
		t.Fatalf("armar el evento: %v", err)
	}
	return dominio.Guardado{ID: "0193f6a8-0000-7000-8000-000000000001", Evento: evento}
}

func TestPublicar(t *testing.T) {
	t.Run("publica en el tema del evento con su grupo, su ID y su tipo", func(t *testing.T) {
		cliente := &clienteEnMemoria{}

		err := sns.NuevoPublicador(cliente, map[string]string{"ventas": temaVentas}).Publicar(t.Context(), guardado(t, "ventas"))
		if err != nil {
			t.Fatalf("Publicar() = %v, quiere nil", err)
		}

		if len(cliente.pedidos) != 1 {
			t.Fatalf("pedidos a SNS = %d, quiere 1", len(cliente.pedidos))
		}
		pedido := cliente.pedidos[0]
		obtenido := map[string]string{
			"tema":   aws.ToString(pedido.TopicArn),
			"cuerpo": aws.ToString(pedido.Message),
			"grupo":  aws.ToString(pedido.MessageGroupId),
			"id":     aws.ToString(pedido.MessageDeduplicationId),
			"tipo":   aws.ToString(pedido.MessageAttributes["tipo"].StringValue),
			"dato":   aws.ToString(pedido.MessageAttributes["tipo"].DataType),
		}
		quiere := map[string]string{
			"tema":   temaVentas,
			"cuerpo": `{"compra":"compra-1"}`,
			"grupo":  "compra-1",
			"id":     "0193f6a8-0000-7000-8000-000000000001",
			"tipo":   "VentaConfirmada",
			"dato":   "String",
		}
		if diff := cmp.Diff(quiere, obtenido); diff != "" {
			t.Errorf("pedido a SNS (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("un tema sin configurar no se publica", func(t *testing.T) {
		cliente := &clienteEnMemoria{}

		err := sns.NuevoPublicador(cliente, map[string]string{"ventas": temaVentas}).Publicar(t.Context(), guardado(t, "salidas"))

		if !errors.Is(err, sns.ErrTemaDesconocido) || len(cliente.pedidos) != 0 {
			t.Errorf("Publicar() = %v con %d pedidos, quiere ErrTemaDesconocido sin llamar a SNS", err, len(cliente.pedidos))
		}
	})

	t.Run("devuelve el error de SNS", func(t *testing.T) {
		errSNS := errors.New("SNS no responde")
		cliente := &clienteEnMemoria{err: errSNS}

		err := sns.NuevoPublicador(cliente, map[string]string{"ventas": temaVentas}).Publicar(t.Context(), guardado(t, "ventas"))

		if !errors.Is(err, errSNS) {
			t.Errorf("Publicar() = %v, quiere errSNS", err)
		}
	})

	t.Run("cambiar el mapa de temas después no cambia el publicador", func(t *testing.T) {
		cliente := &clienteEnMemoria{}
		temas := map[string]string{"ventas": temaVentas}
		publicador := sns.NuevoPublicador(cliente, temas)
		delete(temas, "ventas")

		if err := publicador.Publicar(t.Context(), guardado(t, "ventas")); err != nil {
			t.Errorf("Publicar() = %v, quiere nil: el publicador guarda su propia copia de los temas", err)
		}
	})
}
