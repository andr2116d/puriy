// Package secretos lee de Secrets Manager la credencial del proveedor de comprobantes.
package secretos

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

// Cliente es la parte del cliente de Secrets Manager que se usa aquí.
type Cliente interface {
	GetSecretValue(ctx context.Context, pedido *secretsmanager.GetSecretValueInput, opciones ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error)
}

// Credencial lee el secreto una vez, al arrancar la Lambda. El valor nunca va a un log.
func Credencial(ctx context.Context, cliente Cliente, secreto string) (string, error) {
	salida, err := cliente.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{SecretId: aws.String(secreto)})
	if err != nil {
		return "", fmt.Errorf("leer la credencial del proveedor: %w", err)
	}
	if aws.ToString(salida.SecretString) == "" {
		return "", errors.New("la credencial del proveedor está vacía")
	}
	return aws.ToString(salida.SecretString), nil
}
