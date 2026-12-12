package s3_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/s3"
)

var _ aplicacion.Firmador = (*s3.Firmador)(nil)

func TestFirmarDescarga(t *testing.T) {
	cliente := awss3.New(awss3.Options{Region: "sa-east-1", Credentials: credentials.NewStaticCredentialsProvider("prueba", "prueba", "")})

	enlace, err := s3.NuevoFirmador(cliente, "puriy-project-dev-documentos").
		FirmarDescarga(t.Context(), "boletos/venta-1/3.pdf", "boleto-K7Q2MP-asiento-3.pdf", 15*time.Minute)
	if err != nil {
		t.Fatalf("FirmarDescarga() = %v, quiere nil", err)
	}
	direccion, err := url.Parse(enlace)
	if err != nil {
		t.Fatalf("leer el enlace %q: %v", enlace, err)
	}
	consulta := direccion.Query()

	t.Run("vence a los 15 minutos", func(t *testing.T) {
		if vence := consulta.Get("X-Amz-Expires"); vence != "900" {
			t.Errorf("X-Amz-Expires = %q, quiere 900", vence)
		}
	})

	t.Run("sirve solo para el archivo pedido", func(t *testing.T) {
		if !strings.HasSuffix(direccion.Path, "/boletos/venta-1/3.pdf") {
			t.Errorf("ruta = %q, quiere la del boleto", direccion.Path)
		}
	})

	t.Run("se guarda como PDF con su nombre", func(t *testing.T) {
		if disposicion := consulta.Get("response-content-disposition"); disposicion != `attachment; filename="boleto-K7Q2MP-asiento-3.pdf"` {
			t.Errorf("response-content-disposition = %q", disposicion)
		}
		if tipo := consulta.Get("response-content-type"); tipo != "application/pdf" {
			t.Errorf("response-content-type = %q, quiere application/pdf", tipo)
		}
	})
}

func TestFirmarDescargaDejaBajarElArchivo(t *testing.T) {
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
	bucket := "prueba-documentos-" + strings.ToLower(rand.Text()[:12])
	if _, err := cliente.CreateBucket(t.Context(), &awss3.CreateBucketInput{
		Bucket:                    aws.String(bucket),
		CreateBucketConfiguration: &types.CreateBucketConfiguration{LocationConstraint: types.BucketLocationConstraintSaEast1},
	}); err != nil {
		t.Fatalf("crear el bucket de prueba: %v", err)
	}
	contenido := []byte("%PDF-1.7 boleto de prueba")
	if _, err := cliente.PutObject(t.Context(), &awss3.PutObjectInput{Bucket: aws.String(bucket), Key: aws.String("boletos/venta-1/3.pdf"), Body: bytes.NewReader(contenido)}); err != nil {
		t.Fatalf("subir el boleto: %v", err)
	}
	t.Cleanup(func() {
		ctx := context.Background()
		if _, err := cliente.DeleteObject(ctx, &awss3.DeleteObjectInput{Bucket: aws.String(bucket), Key: aws.String("boletos/venta-1/3.pdf")}); err != nil {
			t.Errorf("borrar el boleto: %v", err)
		}
		if _, err := cliente.DeleteBucket(ctx, &awss3.DeleteBucketInput{Bucket: aws.String(bucket)}); err != nil {
			t.Errorf("borrar el bucket de prueba: %v", err)
		}
	})

	enlace, err := s3.NuevoFirmador(cliente, bucket).FirmarDescarga(t.Context(), "boletos/venta-1/3.pdf", "boleto-K7Q2MP-asiento-3.pdf", 15*time.Minute)
	if err != nil {
		t.Fatalf("FirmarDescarga() = %v", err)
	}
	pedido, err := http.NewRequestWithContext(t.Context(), http.MethodGet, enlace, nil)
	if err != nil {
		t.Fatalf("armar la descarga: %v", err)
	}
	respuesta, err := http.DefaultClient.Do(pedido)
	if err != nil {
		t.Fatalf("bajar el boleto: %v", err)
	}
	obtenido, err := io.ReadAll(respuesta.Body)
	if errCerrar := respuesta.Body.Close(); err == nil {
		err = errCerrar
	}
	if err != nil || respuesta.StatusCode != http.StatusOK || !bytes.Equal(obtenido, contenido) {
		t.Errorf("bajar el boleto = (%d, %q, %v), quiere 200 con el PDF", respuesta.StatusCode, obtenido, err)
	}
}
