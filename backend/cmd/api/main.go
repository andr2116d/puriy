package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/cognito"
	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

const (
	tiempoDeApagado   = 10 * time.Second
	esperaLlavesDeAWS = 5 * time.Second
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := run(context.Background(), os.Getenv); err != nil {
		slog.Error("la API terminó con error", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, variable func(string) string) error {
	// ECS detiene las tareas con SIGTERM; se escucha para terminar las peticiones en curso antes de apagar.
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

	puerto := config.puerto
	verificador := cognito.NuevoVerificador(config.emisores, &http.Client{Timeout: esperaLlavesDeAWS}, time.Now)
	servidor := &http.Server{
		Addr:              ":" + puerto,
		Handler:           nuevoRuteador(aplicacion.NuevaAutorizacion(verificador)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errores := make(chan error, 1)
	go func() {
		errores <- servidor.ListenAndServe()
	}()
	slog.InfoContext(ctx, "API escuchando", "puerto", puerto)

	select {
	case err := <-errores:
		return fmt.Errorf("escuchar en el puerto %s: %w", puerto, err)
	case <-ctx.Done():
	}

	apagado, cancelar := context.WithTimeout(context.Background(), tiempoDeApagado)
	defer cancelar()
	if err := servidor.Shutdown(apagado); err != nil {
		return fmt.Errorf("apagar el servidor: %w", err)
	}
	if err := <-errores; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("escuchar en el puerto %s: %w", puerto, err)
	}
	return nil
}
