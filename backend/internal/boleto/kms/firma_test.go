package kms_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awskms "github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/kms/types"

	"github.com/andr2116d/puriy/backend/internal/boleto/kms"
	reservaaplicacion "github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
)

var _ reservaaplicacion.Verificador = (*kms.Firma)(nil)

type clienteFalso struct {
	err      error
	pedidoS  *awskms.SignInput
	pedidoV  *awskms.VerifyInput
	invalida bool
}

func (c *clienteFalso) Sign(_ context.Context, p *awskms.SignInput, _ ...func(*awskms.Options)) (*awskms.SignOutput, error) {
	c.pedidoS = p
	return &awskms.SignOutput{Signature: []byte("firma")}, c.err
}

func (c *clienteFalso) Verify(_ context.Context, p *awskms.VerifyInput, _ ...func(*awskms.Options)) (*awskms.VerifyOutput, error) {
	c.pedidoV = p
	if c.invalida {
		return nil, &types.KMSInvalidSignatureException{Message: aws.String("Signature is invalid")}
	}
	return &awskms.VerifyOutput{SignatureValid: true}, c.err
}

func TestFirmar(t *testing.T) {
	cliente := &clienteFalso{}

	firma, err := kms.NuevaFirma(cliente, "alias/puriy-project-dev-documentos-firma").Firmar(t.Context(), []byte("venta:12"))

	if err != nil || string(firma) != "firma" {
		t.Fatalf("Firmar() = (%q, %v)", firma, err)
	}
	if aws.ToString(cliente.pedidoS.KeyId) != "alias/puriy-project-dev-documentos-firma" || cliente.pedidoS.SigningAlgorithm != types.SigningAlgorithmSpecEcdsaSha256 || cliente.pedidoS.MessageType != types.MessageTypeRaw || string(cliente.pedidoS.Message) != "venta:12" {
		t.Errorf("pedido de firma = %+v, quiere ECDSA con SHA-256 sobre el mensaje tal cual con la llave de los boletos", cliente.pedidoS)
	}
}

func TestVerificar(t *testing.T) {
	t.Run("una firma de la llave es válida", func(t *testing.T) {
		cliente := &clienteFalso{}
		valida, err := kms.NuevaFirma(cliente, "alias/firma").Verificar(t.Context(), []byte("venta:12"), []byte("firma"))
		if err != nil || !valida {
			t.Errorf("Verificar() = (%v, %v), quiere válida", valida, err)
		}
		if cliente.pedidoV.SigningAlgorithm != types.SigningAlgorithmSpecEcdsaSha256 || cliente.pedidoV.MessageType != types.MessageTypeRaw {
			t.Errorf("pedido de verificación = %+v", cliente.pedidoV)
		}
	})

	t.Run("una firma alterada no es válida, y no es un error", func(t *testing.T) {
		valida, err := kms.NuevaFirma(&clienteFalso{invalida: true}, "alias/firma").Verificar(t.Context(), []byte("venta:12"), []byte("otra"))
		if err != nil || valida {
			t.Errorf("Verificar() = (%v, %v), quiere (false, nil)", valida, err)
		}
	})

	t.Run("si KMS falla, vuelve el error", func(t *testing.T) {
		_, err := kms.NuevaFirma(&clienteFalso{err: errors.New("KMS no responde")}, "alias/firma").Verificar(t.Context(), []byte("venta:12"), []byte("firma"))
		if err == nil {
			t.Error("Verificar() = nil, quiere el error de KMS")
		}
	})
}
