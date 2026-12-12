// Package s3 firma los enlaces con que el navegador baja un boleto o un comprobante directo del
// bucket de documentos, sin pasar por la API.
package s3

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
)

// Firmador firma con los permisos del rol de la API, que solo puede leer boletos y PDF de
// comprobantes: un enlace no sirve para nada más del bucket.
type Firmador struct {
	cliente *awss3.PresignClient
	bucket  string
}

func NuevoFirmador(cliente *awss3.Client, bucket string) *Firmador {
	return &Firmador{cliente: awss3.NewPresignClient(cliente), bucket: bucket}
}

// FirmarDescarga firma también el nombre y el tipo con que se guarda, así el celular lo abre como PDF
// y no como un archivo sin nombre.
func (f *Firmador) FirmarDescarga(ctx context.Context, clave, nombre string, vigencia time.Duration) (string, error) {
	pedido, err := f.cliente.PresignGetObject(ctx, &awss3.GetObjectInput{
		Bucket:                     aws.String(f.bucket),
		Key:                        aws.String(clave),
		ResponseContentDisposition: aws.String(fmt.Sprintf("attachment; filename=%q", nombre)),
		ResponseContentType:        aws.String("application/pdf"),
	}, awss3.WithPresignExpires(vigencia))
	if err != nil {
		return "", fmt.Errorf("firmar la descarga de %s: %w", clave, err)
	}
	return pedido.URL, nil
}
