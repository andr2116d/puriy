// La Lambda publicar-asientos lleva a cada navegador los asientos que se ocupan o se liberan.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"

	"github.com/andr2116d/puriy/backend/internal/reserva/appsync"
	"github.com/andr2116d/puriy/backend/internal/reserva/cola"
)

// El evento debe llegar en pocos segundos; esperar más no sirve y la cola lo vuelve a entregar.
const esperaDeAppSync = 5 * time.Second

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	manejador, err := construir(context.Background(), os.Getenv)
	if err != nil {
		slog.Error("la función no pudo arrancar", "error", err)
		os.Exit(1)
	}
	lambda.Start(manejador.Manejar)
}

func construir(ctx context.Context, variable func(string) string) (*cola.Manejador, error) {
	url := variable("TIEMPO_REAL_URL")
	if url == "" {
		return nil, errors.New("falta la variable de entorno TIEMPO_REAL_URL")
	}
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("configurar las credenciales de AWS: %w", err)
	}
	publicador := appsync.NuevoPublicador(&http.Client{Timeout: esperaDeAppSync}, url, cfg.Region, cfg.Credentials, time.Now)
	return cola.NuevoManejador(publicador), nil
}
