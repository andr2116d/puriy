package secretos_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"

	"github.com/andr2116d/puriy/backend/internal/comprobante/secretos"
)

type clienteFalso struct {
	err    error
	valor  *string
	pedido string
}

func (c *clienteFalso) GetSecretValue(_ context.Context, p *secretsmanager.GetSecretValueInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error) {
	c.pedido = aws.ToString(p.SecretId)
	return &secretsmanager.GetSecretValueOutput{SecretString: c.valor}, c.err
}

func TestCredencial(t *testing.T) {
	t.Run("lee el secreto del proveedor", func(t *testing.T) {
		cliente := &clienteFalso{valor: aws.String("token-del-proveedor")}

		credencial, err := secretos.Credencial(t.Context(), cliente, "arn:secreto")

		if err != nil || credencial != "token-del-proveedor" || cliente.pedido != "arn:secreto" {
			t.Errorf("Credencial() = %q, %v; pidió %q", credencial, err, cliente.pedido)
		}
	})

	t.Run("un secreto vacío es un error", func(t *testing.T) {
		if _, err := secretos.Credencial(t.Context(), &clienteFalso{}, "arn:secreto"); err == nil {
			t.Error("Credencial() = nil, quiere un error")
		}
	})

	t.Run("Secrets Manager caído es un error", func(t *testing.T) {
		if _, err := secretos.Credencial(t.Context(), &clienteFalso{err: errors.New("sin red")}, "arn:secreto"); err == nil {
			t.Error("Credencial() = nil, quiere un error")
		}
	})
}
