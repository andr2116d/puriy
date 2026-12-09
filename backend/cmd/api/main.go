package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/cognito"
	"github.com/andr2116d/puriy/backend/internal/basedatos"
	fotos3 "github.com/andr2116d/puriy/backend/internal/foto/s3"
	programacionaplicacion "github.com/andr2116d/puriy/backend/internal/programacion/aplicacion"
	programacionhttp "github.com/andr2116d/puriy/backend/internal/programacion/httpapi"
	programacionpostgres "github.com/andr2116d/puriy/backend/internal/programacion/postgres"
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
	pool, err := conectarBase(ctx, config.base)
	if err != nil {
		return err
	}
	defer pool.Close()

	programacion, err := serviciosDeProgramacion(ctx, pool, config.bucketMedios)
	if err != nil {
		return err
	}

	puerto := config.puerto
	verificador := cognito.NuevoVerificador(config.emisores, &http.Client{Timeout: esperaLlavesDeAWS}, time.Now)
	servidor := &http.Server{
		Addr:              ":" + puerto,
		Handler:           nuevoRuteador(aplicacion.NuevaAutorizacion(verificador), programacion),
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

// conectarBase entra con contraseña si la hay, como en local; si no, con un token de IAM firmado con
// las credenciales del rol de la tarea, como en AWS.
func conectarBase(ctx context.Context, config basedatos.Configuracion) (*pgxpool.Pool, error) {
	var firmar basedatos.Firmador
	if config.Contrasena == "" {
		aws, err := awsconfig.LoadDefaultConfig(ctx)
		if err != nil {
			return nil, fmt.Errorf("leer las credenciales de AWS: %w", err)
		}
		firmar = basedatos.NuevoFirmadorIAM(config, aws.Region, aws.Credentials)
	}
	pool, err := basedatos.Conectar(ctx, config, firmar)
	if err != nil {
		return nil, fmt.Errorf("conectar a la base: %w", err)
	}
	return pool, nil
}

// serviciosDeProgramacion arma la administración de rutas, buses y salidas. Las fotos se firman con
// las credenciales del rol de la tarea, así que el enlace solo sirve para lo que ese rol puede subir.
func serviciosDeProgramacion(ctx context.Context, pool *pgxpool.Pool, bucketMedios string) (programacionhttp.Servicios, error) {
	aws, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return programacionhttp.Servicios{}, fmt.Errorf("leer las credenciales de AWS: %w", err)
	}
	repositorio := programacionpostgres.NuevoRepositorio(pool)
	firmador := fotos3.NuevoFirmador(awss3.NewFromConfig(aws), bucketMedios)
	return programacionhttp.Servicios{
		Programacion: programacionaplicacion.NuevaProgramacion(repositorio, time.Now),
		Consulta:     programacionaplicacion.NuevaConsulta(repositorio),
		Carga:        programacionaplicacion.NuevaCargaInicial(repositorio, time.Now),
		Fotos:        programacionaplicacion.NuevasFotos(repositorio, firmador, rand.Text),
	}, nil
}
