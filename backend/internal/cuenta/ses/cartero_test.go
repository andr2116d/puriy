package ses_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"

	"github.com/andr2116d/puriy/backend/internal/cuenta/ses"
)

type clienteDePrueba struct {
	pedido *sesv2.SendEmailInput
	err    error
}

func (c *clienteDePrueba) SendEmail(_ context.Context, pedido *sesv2.SendEmailInput, _ ...func(*sesv2.Options)) (*sesv2.SendEmailOutput, error) {
	c.pedido = pedido
	return &sesv2.SendEmailOutput{}, c.err
}

func TestMandarCodigo(t *testing.T) {
	t.Run("manda el código desde el remitente del entorno solo a la persona", func(t *testing.T) {
		cliente := &clienteDePrueba{}
		cartero := ses.NuevoCartero(cliente, "no-reply@dev.puriy.pe", "puriy-project-dev-correo")

		if err := cartero.MandarCodigo(t.Context(), "ana@correo.pe", "000007"); err != nil {
			t.Fatalf("MandarCodigo() = %v", err)
		}
		pedido := cliente.pedido
		if aws.ToString(pedido.FromEmailAddress) != "Puriy <no-reply@dev.puriy.pe>" {
			t.Errorf("remitente = %q", aws.ToString(pedido.FromEmailAddress))
		}
		if len(pedido.Destination.ToAddresses) != 1 || pedido.Destination.ToAddresses[0] != "ana@correo.pe" || len(pedido.Destination.BccAddresses) != 0 {
			t.Errorf("destino = %+v, quiere solo a ana@correo.pe", pedido.Destination)
		}
		texto := aws.ToString(pedido.Content.Simple.Body.Text.Data)
		if !strings.Contains(texto, "000007") || !strings.Contains(texto, "15 minutos") {
			t.Errorf("texto = %q, quiere el código y su vigencia", texto)
		}
		if aws.ToString(pedido.Content.Simple.Subject.Data) != "Tu código de Puriy: 000007" {
			t.Errorf("asunto = %q", aws.ToString(pedido.Content.Simple.Subject.Data))
		}
	})

	t.Run("sale por el configuration set, que avisa si el correo rebota", func(t *testing.T) {
		cliente := &clienteDePrueba{}
		if err := ses.NuevoCartero(cliente, "no-reply@dev.puriy.pe", "puriy-project-dev-correo").MandarCodigo(t.Context(), "ana@correo.pe", "000007"); err != nil {
			t.Fatalf("MandarCodigo() = %v", err)
		}
		if aws.ToString(cliente.pedido.ConfigurationSetName) != "puriy-project-dev-correo" {
			t.Errorf("configuration set = %q, quiere puriy-project-dev-correo", aws.ToString(cliente.pedido.ConfigurationSetName))
		}
	})

	t.Run("sin configuration set, como en local, no nombra ninguno", func(t *testing.T) {
		cliente := &clienteDePrueba{}
		if err := ses.NuevoCartero(cliente, "no-reply@puriy.local", "").MandarCodigo(t.Context(), "ana@correo.pe", "000007"); err != nil {
			t.Fatalf("MandarCodigo() = %v", err)
		}
		if cliente.pedido.ConfigurationSetName != nil {
			t.Errorf("configuration set = %q, quiere ninguno", aws.ToString(cliente.pedido.ConfigurationSetName))
		}
	})

	t.Run("si SES falla lo dice", func(t *testing.T) {
		caido := errors.New("ses caído")
		err := ses.NuevoCartero(&clienteDePrueba{err: caido}, "no-reply@dev.puriy.pe", "").MandarCodigo(t.Context(), "ana@correo.pe", "000007")
		if !errors.Is(err, caido) {
			t.Errorf("MandarCodigo() = %v, quiere el error de SES", err)
		}
	})
}
