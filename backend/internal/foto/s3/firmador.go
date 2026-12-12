package s3

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/andr2116d/puriy/backend/internal/programacion/aplicacion"
)

// Un enlace firmado vale solo para subir una foto en seguida; si alguien lo copia después, ya no
// sirve.
const vigenciaDeSubida = 5 * time.Minute

var _ aplicacion.Firmador = (*Firmador)(nil)

// Firmador da enlaces para subir una foto directo al bucket, con los permisos de quien firma.
type Firmador struct {
	cliente *awss3.PresignClient
	bucket  string
}

func NuevoFirmador(cliente *awss3.Client, bucket string) *Firmador {
	return &Firmador{cliente: awss3.NewPresignClient(cliente), bucket: bucket}
}

// FirmarSubida firma también el tipo de contenido, así el enlace no sirve para subir otro tipo de
// archivo.
func (f *Firmador) FirmarSubida(ctx context.Context, clave, tipoContenido string) (string, error) {
	pedido, err := f.cliente.PresignPutObject(ctx, &awss3.PutObjectInput{
		Bucket:      aws.String(f.bucket),
		Key:         aws.String(clave),
		ContentType: aws.String(tipoContenido),
	}, awss3.WithPresignExpires(vigenciaDeSubida))
	if err != nil {
		return "", fmt.Errorf("firmar la subida de %s: %w", clave, err)
	}
	return pedido.URL, nil
}
