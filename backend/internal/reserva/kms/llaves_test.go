package kms_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awskms "github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/kms/types"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/kms"
)

var _ aplicacion.Llaves = (*kms.Llaves)(nil)

type clienteFalso struct {
	err   error
	llave string
}

func (c *clienteFalso) Encrypt(_ context.Context, p *awskms.EncryptInput, _ ...func(*awskms.Options)) (*awskms.EncryptOutput, error) {
	c.llave = aws.ToString(p.KeyId)
	return &awskms.EncryptOutput{CiphertextBlob: []byte("cifrado")}, c.err
}

func (c *clienteFalso) Decrypt(_ context.Context, p *awskms.DecryptInput, _ ...func(*awskms.Options)) (*awskms.DecryptOutput, error) {
	c.llave = aws.ToString(p.KeyId)
	return &awskms.DecryptOutput{Plaintext: append([]byte("descifrado de "), p.CiphertextBlob...)}, c.err
}

func (c *clienteFalso) GenerateMac(_ context.Context, p *awskms.GenerateMacInput, _ ...func(*awskms.Options)) (*awskms.GenerateMacOutput, error) {
	c.llave = aws.ToString(p.KeyId)
	if p.MacAlgorithm != types.MacAlgorithmSpecHmacSha256 {
		return nil, errors.New("algoritmo inesperado")
	}
	return &awskms.GenerateMacOutput{Mac: []byte("huella")}, c.err
}

func TestLlaves(t *testing.T) {
	cliente := &clienteFalso{}
	llaves := kms.NuevasLlaves(cliente, "alias/cifrado", "alias/huella")

	cifrado, err := llaves.Cifrar(t.Context(), []byte("45678912"))
	if err != nil || string(cifrado) != "cifrado" || cliente.llave != "alias/cifrado" {
		t.Errorf("Cifrar() = (%q, %v) con %s", cifrado, err, cliente.llave)
	}
	huella, err := llaves.Huella(t.Context(), []byte("45678912"))
	if err != nil || string(huella) != "huella" || cliente.llave != "alias/huella" {
		t.Errorf("Huella() = (%q, %v) con %s", huella, err, cliente.llave)
	}

	claro, err := llaves.Descifrar(t.Context(), []byte("cifrado"))
	if err != nil || string(claro) != "descifrado de cifrado" || cliente.llave != "alias/cifrado" {
		t.Errorf("Descifrar() = (%q, %v) con %s", claro, err, cliente.llave)
	}

	cliente.err = errors.New("KMS no responde")
	if _, err := llaves.Cifrar(t.Context(), nil); err == nil {
		t.Error("Cifrar() con KMS caído = nil, quiere un error")
	}
	if _, err := llaves.Descifrar(t.Context(), nil); err == nil {
		t.Error("Descifrar() con KMS caído = nil, quiere un error")
	}
}
