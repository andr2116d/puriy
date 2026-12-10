// Package kms protege los datos personales con las llaves de KMS.
package kms

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awskms "github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/aws/aws-sdk-go-v2/service/kms/types"
)

// Cliente es la parte del cliente de KMS que usan las llaves.
type Cliente interface {
	Encrypt(ctx context.Context, pedido *awskms.EncryptInput, opciones ...func(*awskms.Options)) (*awskms.EncryptOutput, error)
	GenerateMac(ctx context.Context, pedido *awskms.GenerateMacInput, opciones ...func(*awskms.Options)) (*awskms.GenerateMacOutput, error)
}

type Llaves struct {
	cliente Cliente
	cifrado string
	huella  string
}

// NuevasLlaves recibe el alias de la llave que cifra y el de la que calcula huellas.
func NuevasLlaves(cliente Cliente, cifrado, huella string) *Llaves {
	return &Llaves{cliente: cliente, cifrado: cifrado, huella: huella}
}

// Cifrar cifra en KMS, que acepta hasta 4 KB: de sobra para los datos de una persona.
func (l *Llaves) Cifrar(ctx context.Context, datos []byte) ([]byte, error) {
	salida, err := l.cliente.Encrypt(ctx, &awskms.EncryptInput{KeyId: aws.String(l.cifrado), Plaintext: datos})
	if err != nil {
		return nil, fmt.Errorf("cifrar con KMS: %w", err)
	}
	return salida.CiphertextBlob, nil
}

func (l *Llaves) Huella(ctx context.Context, datos []byte) ([]byte, error) {
	salida, err := l.cliente.GenerateMac(ctx, &awskms.GenerateMacInput{KeyId: aws.String(l.huella), Message: datos, MacAlgorithm: types.MacAlgorithmSpecHmacSha256})
	if err != nil {
		return nil, fmt.Errorf("calcular la huella con KMS: %w", err)
	}
	return salida.Mac, nil
}
