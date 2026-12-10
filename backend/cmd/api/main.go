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
	busquedaaplicacion "github.com/andr2116d/puriy/backend/internal/busqueda/aplicacion"
	busquedapostgres "github.com/andr2116d/puriy/backend/internal/busqueda/postgres"
	"github.com/andr2116d/puriy/backend/internal/busqueda/valkey"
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
	pool, err := basedatos.ConectarComoTarea(ctx, config.base)
	if err != nil {
		return err
	}
	defer pool.Close()

	programacion, err := serviciosDeProgramacion(ctx, pool, config.bucketMedios, config.datosDeEjemplo)
	if err != nil {
		return err
	}

	viajes, cerrarCache := viajesDeLaBusqueda(ctx, pool, config.cache)
	defer cerrarCache()
	buscador := busquedaaplicacion.NuevoBuscador(viajes, time.Now)

	puerto := config.puerto
	verificador := cognito.NuevoVerificador(config.emisores, &http.Client{Timeout: esperaLlavesDeAWS}, time.Now)
	servidor := &http.Server{
		Addr:              ":" + puerto,
		Handler:           nuevoRuteador(aplicacion.NuevaAutorizacion(verificador), programacion, buscador),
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

// viajesDeLaBusqueda pone Valkey delante de la base si hay caché. Si Valkey no responde al arrancar,
// la API arranca igual y busca en la base: la caché solo alivia la carga, no es necesaria.
func viajesDeLaBusqueda(ctx context.Context, pool *pgxpool.Pool, config *valkey.Configuracion) (busquedaaplicacion.Viajes, func()) {
	repositorio := busquedapostgres.NuevoRepositorio(pool)
	if config == nil {
		return repositorio, func() {}
	}
	cliente, err := valkey.Conectar(*config)
	if err != nil {
		slog.WarnContext(ctx, "la búsqueda va directo a la base porque Valkey no responde", "error", err)
		return repositorio, func() {}
	}
	return valkey.NuevaCache(cliente, repositorio), cliente.Close
}

// serviciosDeProgramacion arma la administración de rutas, buses y salidas. Las fotos se firman con
// las credenciales del rol de la tarea, así que el enlace solo sirve para lo que ese rol puede subir.
func serviciosDeProgramacion(ctx context.Context, pool *pgxpool.Pool, bucketMedios string, datosDeEjemplo bool) (programacionhttp.Servicios, error) {
	aws, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return programacionhttp.Servicios{}, fmt.Errorf("leer las credenciales de AWS: %w", err)
	}
	repositorio := programacionpostgres.NuevoRepositorio(pool)
	firmador := fotos3.NuevoFirmador(awss3.NewFromConfig(aws), bucketMedios)
	servicios := programacionhttp.Servicios{
		Programacion: programacionaplicacion.NuevaProgramacion(repositorio, time.Now),
		Consulta:     programacionaplicacion.NuevaConsulta(repositorio),
		Fotos:        programacionaplicacion.NuevasFotos(repositorio, firmador, rand.Text),
	}
	if datosDeEjemplo {
		servicios.Carga = programacionaplicacion.NuevaCargaInicial(repositorio, time.Now)
	}
	return servicios, nil
}
