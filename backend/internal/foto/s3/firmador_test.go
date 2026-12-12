package s3_test

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/andr2116d/puriy/backend/internal/foto/s3"
)

func TestFirmarSubidaVenceEnCincoMinutos(t *testing.T) {
	cliente := awss3.New(awss3.Options{Region: "sa-east-1", Credentials: credentials.NewStaticCredentialsProvider("prueba", "prueba", "")})

	enlace, err := s3.NuevoFirmador(cliente, "puriy-project-dev-medios").FirmarSubida(t.Context(), "originales/buses/7/frente.jpg", "image/jpeg")
	if err != nil {
		t.Fatalf("FirmarSubida() = %v, quiere nil", err)
	}
	direccion, err := url.Parse(enlace)
	if err != nil {
		t.Fatalf("leer el enlace %q: %v", enlace, err)
	}
	if vence := direccion.Query().Get("X-Amz-Expires"); vence != "300" {
		t.Errorf("X-Amz-Expires = %q, quiere 300", vence)
	}
}

func TestFirmarSubidaDejaSubirLaFoto(t *testing.T) {
	cliente, bucket := bucketDePrueba(t)
	firmador := s3.NuevoFirmador(cliente, bucket)
	contenido := []byte("\xFF\xD8\xFF foto de prueba")

	enlace, err := firmador.FirmarSubida(t.Context(), "originales/buses/7/frente.jpg", "image/jpeg")
	if err != nil {
		t.Fatalf("FirmarSubida() = %v, quiere nil", err)
	}
	pedido, err := http.NewRequestWithContext(t.Context(), http.MethodPut, enlace, bytes.NewReader(contenido))
	if err != nil {
		t.Fatalf("armar la subida: %v", err)
	}
	pedido.Header.Set("Content-Type", "image/jpeg")
	respuesta, err := http.DefaultClient.Do(pedido)
	if err != nil {
		t.Fatalf("subir la foto: %v", err)
	}
	if err := respuesta.Body.Close(); err != nil {
		t.Fatalf("cerrar la respuesta: %v", err)
	}
	if respuesta.StatusCode != http.StatusOK {
		t.Fatalf("subir la foto = %d, quiere 200", respuesta.StatusCode)
	}

	guardada, err := cliente.GetObject(t.Context(), &awss3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String("originales/buses/7/frente.jpg")})
	if err != nil {
		t.Fatalf("leer la foto subida: %v", err)
	}
	obtenido, err := io.ReadAll(guardada.Body)
	if errCerrar := guardada.Body.Close(); err == nil {
		err = errCerrar
	}
	if err != nil || !bytes.Equal(obtenido, contenido) {
		t.Errorf("foto subida = (%q, %v), quiere %q", obtenido, err, contenido)
	}
}
