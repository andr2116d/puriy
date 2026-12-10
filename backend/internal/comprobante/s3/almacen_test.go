package s3_test

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/andr2116d/puriy/backend/internal/comprobante/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/comprobante/s3"
)

var _ aplicacion.Almacen = (*s3.Almacen)(nil)

type clienteFalso struct {
	err                            error
	bucket, clave, tipo, contenido string
}

func (c *clienteFalso) PutObject(_ context.Context, p *awss3.PutObjectInput, _ ...func(*awss3.Options)) (*awss3.PutObjectOutput, error) {
	contenido, _ := io.ReadAll(p.Body)
	c.bucket, c.clave, c.tipo, c.contenido = aws.ToString(p.Bucket), aws.ToString(p.Key), aws.ToString(p.ContentType), string(contenido)
	return &awss3.PutObjectOutput{}, c.err
}

func TestAlmacen(t *testing.T) {
	cliente := &clienteFalso{}
	almacen := s3.NuevoAlmacen(cliente, "puriy-project-dev-documentos")

	err := almacen.Guardar(t.Context(), "ventas/v-1/B001-1.pdf", []byte("%PDF"), "application/pdf")

	if err != nil || cliente.bucket != "puriy-project-dev-documentos" || cliente.clave != "ventas/v-1/B001-1.pdf" || cliente.tipo != "application/pdf" || cliente.contenido != "%PDF" {
		t.Errorf("Guardar() = %v; subió %+v", err, cliente)
	}

	cliente.err = errors.New("S3 no responde")
	if err := almacen.Guardar(t.Context(), "ventas/v-1/B001-1.xml", nil, "application/xml"); err == nil {
		t.Error("Guardar() con S3 caído = nil, quiere un error")
	}
}
