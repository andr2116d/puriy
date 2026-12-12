// Package s3 guarda y lee los archivos del bucket privado de documentos (comprobantes, boletos y
// manifiestos), que los cifra con su llave de KMS.
package s3

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
)

// Cliente es la parte del cliente de S3 que usa el almacén.
type Cliente interface {
	PutObject(ctx context.Context, pedido *awss3.PutObjectInput, opciones ...func(*awss3.Options)) (*awss3.PutObjectOutput, error)
	GetObject(ctx context.Context, pedido *awss3.GetObjectInput, opciones ...func(*awss3.Options)) (*awss3.GetObjectOutput, error)
}

type Almacen struct {
	cliente Cliente
	bucket  string
}

func NuevoAlmacen(cliente Cliente, bucket string) *Almacen {
	return &Almacen{cliente: cliente, bucket: bucket}
}

// Guardar sube el archivo con la misma clave cada vez, así un reintento lo reemplaza y no deja
// copias.
func (a *Almacen) Guardar(ctx context.Context, clave string, contenido []byte, tipoContenido string) error {
	_, err := a.cliente.PutObject(ctx, &awss3.PutObjectInput{
		Bucket:      aws.String(a.bucket),
		Key:         aws.String(clave),
		Body:        bytes.NewReader(contenido),
		ContentType: aws.String(tipoContenido),
	})
	if err != nil {
		return fmt.Errorf("subir %s a %s: %w", clave, a.bucket, err)
	}
	return nil
}

func (a *Almacen) Leer(ctx context.Context, clave string) (contenido []byte, err error) {
	salida, err := a.cliente.GetObject(ctx, &awss3.GetObjectInput{Bucket: aws.String(a.bucket), Key: aws.String(clave)})
	if err != nil {
		return nil, fmt.Errorf("leer %s del bucket: %w", clave, err)
	}
	defer func() { err = errors.Join(err, salida.Body.Close()) }()
	contenido, err = io.ReadAll(salida.Body)
	if err != nil {
		return nil, fmt.Errorf("leer %s del bucket: %w", clave, err)
	}
	return contenido, nil
}
