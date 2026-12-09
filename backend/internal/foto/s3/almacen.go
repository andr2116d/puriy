package s3

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/andr2116d/puriy/backend/internal/foto/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/foto/dominio"
)

const (
	// Ninguna foto de un celular o una cámara pesa tanto; un archivo más grande no se carga en memoria.
	maxBytes = 30 << 20
	// La clave de cada tamaño sale de la foto original, que no cambia, así que CloudFront y el
	// navegador pueden guardarla un día sin volver a pedirla.
	cacheControl = "public, max-age=86400"
)

var _ aplicacion.Almacen = (*Almacen)(nil)

type Almacen struct {
	cliente *awss3.Client
	bucket  string
}

func NuevoAlmacen(cliente *awss3.Client, bucket string) *Almacen {
	return &Almacen{cliente: cliente, bucket: bucket}
}

// Leer falla con dominio.ErrFotoDemasiadoGrande si el archivo pesa más de 30 MB.
func (a *Almacen) Leer(ctx context.Context, clave string) ([]byte, error) {
	salida, err := a.cliente.GetObject(ctx, &awss3.GetObjectInput{Bucket: aws.String(a.bucket), Key: aws.String(clave)})
	if err != nil {
		return nil, fmt.Errorf("pedir %s a S3: %w", clave, err)
	}
	contenido, err := io.ReadAll(io.LimitReader(salida.Body, maxBytes+1))
	if err := errors.Join(err, salida.Body.Close()); err != nil {
		return nil, fmt.Errorf("bajar %s de S3: %w", clave, err)
	}
	if len(contenido) > maxBytes {
		return nil, dominio.ErrFotoDemasiadoGrande
	}
	return contenido, nil
}

func (a *Almacen) Guardar(ctx context.Context, clave string, contenido []byte, tipoContenido string) error {
	_, err := a.cliente.PutObject(ctx, &awss3.PutObjectInput{
		Bucket:       aws.String(a.bucket),
		Key:          aws.String(clave),
		Body:         bytes.NewReader(contenido),
		ContentType:  aws.String(tipoContenido),
		CacheControl: aws.String(cacheControl),
	})
	if err != nil {
		return fmt.Errorf("subir %s a S3: %w", clave, err)
	}
	return nil
}
