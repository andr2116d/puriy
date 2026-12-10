// Package kms protege los datos personales con las llaves de KMS.
package kms

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awskms "github.com/aws/aws-sdk-go-v2/service/kms"
)

// Cliente es la parte del cliente de KMS que usan las llaves.
type Cliente interface {
	Encrypt(ctx context.Context, pedido *awskms.EncryptInput, opciones ...func(*awskms.Options)) (*awskms.EncryptOutput, error)
}

type Llaves struct {
	cliente Cliente
	cifrado string
}

// NuevasLlaves recibe el alias de la llave que cifra.
func NuevasLlaves(cliente Cliente, cifrado string) *Llaves {
	return &Llaves{cliente: cliente, cifrado: cifrado}
}

// Cifrar cifra en KMS, que acepta hasta 4 KB: de sobra para los datos de una persona.
func (l *Llaves) Cifrar(ctx context.Context, datos []byte) ([]byte, error) {
	salida, err := l.cliente.Encrypt(ctx, &awskms.EncryptInput{KeyId: aws.String(l.cifrado), Plaintext: datos})
	if err != nil {
		return nil, fmt.Errorf("cifrar con KMS: %w", err)
	}
	return salida.CiphertextBlob, nil
}
