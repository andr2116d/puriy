// El trabajador del núcleo publica en SNS los eventos que el núcleo guarda junto con cada cambio.
// Corre con la misma imagen que la API, con otro programa.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awssns "github.com/aws/aws-sdk-go-v2/service/sns"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
	"github.com/andr2116d/puriy/backend/internal/eventos/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/eventos/postgres"
	"github.com/andr2116d/puriy/backend/internal/eventos/sns"
)

const (
	// Cada vuelta publica pocos eventos para no tener mucho tiempo el candado de publicación.
	eventosPorVuelta = 10
	// Sin pendientes, un evento espera a lo sumo un segundo antes de salir hacia sus consumidores.
	esperaSinPendientes = time.Second
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(context.Background(), os.Getenv); err != nil {
		slog.Error("el trabajador terminó con error", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, variable func(string) string) error {
	// ECS detiene las tareas con SIGTERM; el lote en curso termina o se suelta y queda pendiente.
	ctx, detener := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer detener()

	config, err := leerConfiguracion(variable)
	if err != nil {
		return fmt.Errorf("leer configuración: %w", err)
	}
	pool, err := basedatos.ConectarComoTarea(ctx, config.base)
	if err != nil {
		return err
	}
	defer pool.Close()
	aws, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("leer las credenciales de AWS: %w", err)
	}

	publicacion := aplicacion.NuevaPublicacion(
		postgres.NuevaBandeja(pool),
		sns.NuevoPublicador(awssns.NewFromConfig(aws), config.temas),
		eventosPorVuelta,
	)
	slog.InfoContext(ctx, "trabajador publicando eventos", "temas", len(config.temas))
	return trabajar(ctx, publicacion.PublicarPendientes, esperaSinPendientes)
}
