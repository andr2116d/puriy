package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/andr2116d/puriy/backend/internal/foto/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/foto/evento"
	"github.com/andr2116d/puriy/backend/internal/foto/s3"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	manejador, err := construir(context.Background(), os.Getenv)
	if err != nil {
		slog.Error("la función no pudo arrancar", "error", err)
		os.Exit(1)
	}
	lambda.Start(manejador.Manejar)
}

// construir arma el manejador una sola vez, antes de la primera invocación, así el cliente de S3
// se reutiliza entre eventos.
func construir(ctx context.Context, variable func(string) string) (*evento.Manejador, error) {
	bucket := variable("BUCKET_MEDIOS")
	if bucket == "" {
		return nil, errors.New("falta la variable de entorno BUCKET_MEDIOS")
	}
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("configurar el cliente de AWS: %w", err)
	}
	almacen := s3.NuevoAlmacen(awss3.NewFromConfig(cfg), bucket)
	return evento.NuevoManejador(aplicacion.NuevoRedimensionador(almacen)), nil
}
