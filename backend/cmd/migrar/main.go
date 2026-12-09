package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
	"github.com/andr2116d/puriy/backend/migraciones"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(context.Background(), os.Getenv); err != nil {
		slog.Error("las migraciones terminaron con error", "error", err)
		os.Exit(1)
	}
}

// run entra con el usuario administrador, el único que puede crear y cambiar tablas.
func run(ctx context.Context, variable func(string) string) error {
	ctx, detener := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer detener()

	config, err := basedatos.LeerConfiguracion(variable)
	if err != nil {
		return fmt.Errorf("leer configuración: %w", err)
	}
	pool, err := basedatos.Conectar(ctx, config, nil)
	if err != nil {
		return fmt.Errorf("conectar a la base: %w", err)
	}
	defer pool.Close()

	aplicadas, err := basedatos.Migrar(ctx, pool, migraciones.Archivos)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "migraciones al día", "aplicadas", aplicadas)
	return nil
}
