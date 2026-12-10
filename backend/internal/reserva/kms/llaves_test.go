package kms_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awskms "github.com/aws/aws-sdk-go-v2/service/kms"

	"github.com/andr2116d/puriy/backend/internal/reserva/kms"
)

type clienteFalso struct {
	err   error
	llave string
}

func (c *clienteFalso) Encrypt(_ context.Context, p *awskms.EncryptInput, _ ...func(*awskms.Options)) (*awskms.EncryptOutput, error) {
	c.llave = aws.ToString(p.KeyId)
	return &awskms.EncryptOutput{CiphertextBlob: []byte("cifrado")}, c.err
}

func TestLlaves(t *testing.T) {
	cliente := &clienteFalso{}
	llaves := kms.NuevasLlaves(cliente, "alias/cifrado")

	cifrado, err := llaves.Cifrar(t.Context(), []byte("45678912"))
	if err != nil || string(cifrado) != "cifrado" || cliente.llave != "alias/cifrado" {
		t.Errorf("Cifrar() = (%q, %v) con %s", cifrado, err, cliente.llave)
	}
	cliente.err = errors.New("KMS no responde")
	if _, err := llaves.Cifrar(t.Context(), nil); err == nil {
		t.Error("Cifrar() con KMS caído = nil, quiere un error")
	}
}
