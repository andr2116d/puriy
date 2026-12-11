// Package kms firma y verifica el QR de los boletos con la llave asimétrica de KMS.
package kms

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awskms "github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/kms/types"
)

// Cliente es la parte del cliente de KMS que usa la firma.
type Cliente interface {
	Sign(ctx context.Context, pedido *awskms.SignInput, opciones ...func(*awskms.Options)) (*awskms.SignOutput, error)
	Verify(ctx context.Context, pedido *awskms.VerifyInput, opciones ...func(*awskms.Options)) (*awskms.VerifyOutput, error)
}

// Firma usa una llave de curva elíptica P-256: la clave privada nunca sale de KMS.
type Firma struct {
	cliente Cliente
	llave   string
}

func NuevaFirma(cliente Cliente, llave string) *Firma {
	return &Firma{cliente: cliente, llave: llave}
}

func (f *Firma) Firmar(ctx context.Context, mensaje []byte) ([]byte, error) {
	salida, err := f.cliente.Sign(ctx, &awskms.SignInput{
		KeyId:            aws.String(f.llave),
		Message:          mensaje,
		MessageType:      types.MessageTypeRaw,
		SigningAlgorithm: types.SigningAlgorithmSpecEcdsaSha256,
	})
	if err != nil {
		return nil, fmt.Errorf("firmar con KMS: %w", err)
	}
	return salida.Signature, nil
}

// Verificar devuelve falso, sin error, para una firma que no es de la llave: KMS lo avisa con un
// error propio, que aquí no es una falla.
func (f *Firma) Verificar(ctx context.Context, mensaje, firma []byte) (bool, error) {
	salida, err := f.cliente.Verify(ctx, &awskms.VerifyInput{
		KeyId:            aws.String(f.llave),
		Message:          mensaje,
		MessageType:      types.MessageTypeRaw,
		Signature:        firma,
		SigningAlgorithm: types.SigningAlgorithmSpecEcdsaSha256,
	})
	var invalida *types.KMSInvalidSignatureException
	if errors.As(err, &invalida) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("verificar con KMS: %w", err)
	}
	return salida.SignatureValid, nil
}
