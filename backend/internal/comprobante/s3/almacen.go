// Package s3 guarda los archivos de los comprobantes en el bucket privado de documentos, que los
// cifra con su llave de KMS.
package s3

import (
	"bytes"
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
)

// Cliente es la parte del cliente de S3 que usa el almacén.
type Cliente interface {
	PutObject(ctx context.Context, pedido *awss3.PutObjectInput, opciones ...func(*awss3.Options)) (*awss3.PutObjectOutput, error)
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
