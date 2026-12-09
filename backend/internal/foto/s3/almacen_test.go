package s3_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/andr2116d/puriy/backend/internal/foto/dominio"
	"github.com/andr2116d/puriy/backend/internal/foto/s3"
)

// bucketDePrueba crea un bucket vacío en el S3 de LocalStack que apunta AWS_ENDPOINT_URL.
func bucketDePrueba(t *testing.T) (*awss3.Client, string) {
	t.Helper()
	if testing.Short() || os.Getenv("AWS_ENDPOINT_URL") == "" {
		t.Skip("requiere LocalStack en AWS_ENDPOINT_URL")
	}
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	cfg, err := config.LoadDefaultConfig(t.Context(), config.WithRegion("sa-east-1"))
	if err != nil {
		t.Fatalf("configurar el cliente: %v", err)
	}
	cliente := awss3.NewFromConfig(cfg)
	bucket := "prueba-medios-" + strings.ToLower(rand.Text()[:12])
	_, err = cliente.CreateBucket(t.Context(), &awss3.CreateBucketInput{
		Bucket:                    aws.String(bucket),
		CreateBucketConfiguration: &types.CreateBucketConfiguration{LocationConstraint: types.BucketLocationConstraintSaEast1},
	})
	if err != nil {
		t.Fatalf("crear el bucket de prueba: %v", err)
	}
	t.Cleanup(func() {
		ctx := context.Background()
		objetos, err := cliente.ListObjectsV2(ctx, &awss3.ListObjectsV2Input{Bucket: aws.String(bucket)})
		if err != nil {
			t.Errorf("listar el bucket de prueba: %v", err)
			return
		}
		for _, o := range objetos.Contents {
			if _, err := cliente.DeleteObject(ctx, &awss3.DeleteObjectInput{Bucket: aws.String(bucket), Key: o.Key}); err != nil {
				t.Errorf("borrar %s: %v", aws.ToString(o.Key), err)
			}
		}
		if _, err := cliente.DeleteBucket(ctx, &awss3.DeleteBucketInput{Bucket: aws.String(bucket)}); err != nil {
			t.Errorf("borrar el bucket de prueba: %v", err)
		}
	})
	return cliente, bucket
}

func TestGuardarYLeer(t *testing.T) {
	cliente, bucket := bucketDePrueba(t)
	almacen := s3.NuevoAlmacen(cliente, bucket)
	contenido := []byte("\xFF\xD8\xFF foto de prueba")

	if err := almacen.Guardar(t.Context(), "fotos/400/buses/ABC-123/frente.jpg", contenido, "image/jpeg"); err != nil {
		t.Fatalf("Guardar() = %v", err)
	}
	obtenido, err := almacen.Leer(t.Context(), "fotos/400/buses/ABC-123/frente.jpg")
	if err != nil {
		t.Fatalf("Leer() = %v", err)
	}

	if !bytes.Equal(obtenido, contenido) {
		t.Errorf("Leer() = %q, quiere %q", obtenido, contenido)
	}
	cabecera, err := cliente.HeadObject(t.Context(), &awss3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String("fotos/400/buses/ABC-123/frente.jpg")})
	if err != nil {
		t.Fatalf("leer la cabecera: %v", err)
	}
	if aws.ToString(cabecera.ContentType) != "image/jpeg" || aws.ToString(cabecera.CacheControl) != "public, max-age=86400" {
		t.Errorf("la foto quedó con tipo %q y caché %q, quiere image/jpeg y public, max-age=86400", aws.ToString(cabecera.ContentType), aws.ToString(cabecera.CacheControl))
	}
}

func TestLeerUnaFotoQueNoExiste(t *testing.T) {
	cliente, bucket := bucketDePrueba(t)

	if _, err := s3.NuevoAlmacen(cliente, bucket).Leer(t.Context(), "originales/no-existe.png"); err == nil {
		t.Error("Leer(una foto que no existe) = nil, quiere un error")
	}
}

func TestLeerUnArchivoDemasiadoPesado(t *testing.T) {
	cliente, bucket := bucketDePrueba(t)
	_, err := cliente.PutObject(t.Context(), &awss3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String("originales/enorme.png"),
		Body:   bytes.NewReader(make([]byte, 30<<20+1)),
	})
	if err != nil {
		t.Fatalf("subir el archivo de prueba: %v", err)
	}

	_, err = s3.NuevoAlmacen(cliente, bucket).Leer(t.Context(), "originales/enorme.png")

	if !errors.Is(err, dominio.ErrFotoDemasiadoGrande) {
		t.Errorf("Leer(un archivo de 30 MB y un byte) = %v, quiere %v", err, dominio.ErrFotoDemasiadoGrande)
	}
}
