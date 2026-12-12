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
	"sync"
	"syscall"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	cip "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	awskms "github.com/aws/aws-sdk-go-v2/service/kms"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/jackc/pgx/v5/pgxpool"
	valkeygo "github.com/valkey-io/valkey-go"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/cognito"
	"github.com/andr2116d/puriy/backend/internal/basedatos"
	boletokms "github.com/andr2116d/puriy/backend/internal/boleto/kms"
	busquedaaplicacion "github.com/andr2116d/puriy/backend/internal/busqueda/aplicacion"
	busquedahttp "github.com/andr2116d/puriy/backend/internal/busqueda/httpapi"
	busquedapostgres "github.com/andr2116d/puriy/backend/internal/busqueda/postgres"
	"github.com/andr2116d/puriy/backend/internal/busqueda/valkey"
	cajaaplicacion "github.com/andr2116d/puriy/backend/internal/caja/aplicacion"
	cajapostgres "github.com/andr2116d/puriy/backend/internal/caja/postgres"
	correoses "github.com/andr2116d/puriy/backend/internal/correo/ses"
	cuentaaplicacion "github.com/andr2116d/puriy/backend/internal/cuenta/aplicacion"
	cuentacognito "github.com/andr2116d/puriy/backend/internal/cuenta/cognito"
	cuentahttp "github.com/andr2116d/puriy/backend/internal/cuenta/httpapi"
	cuentapostgres "github.com/andr2116d/puriy/backend/internal/cuenta/postgres"
	cuentases "github.com/andr2116d/puriy/backend/internal/cuenta/ses"
	cuentavalkey "github.com/andr2116d/puriy/backend/internal/cuenta/valkey"
	fotos3 "github.com/andr2116d/puriy/backend/internal/foto/s3"
	programacionaplicacion "github.com/andr2116d/puriy/backend/internal/programacion/aplicacion"
	programacionhttp "github.com/andr2116d/puriy/backend/internal/programacion/httpapi"
	programacionpostgres "github.com/andr2116d/puriy/backend/internal/programacion/postgres"
	reservaaplicacion "github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	reservahttp "github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
	reservakms "github.com/andr2116d/puriy/backend/internal/reserva/kms"
	"github.com/andr2116d/puriy/backend/internal/reserva/pasarela"
	reservapostgres "github.com/andr2116d/puriy/backend/internal/reserva/postgres"
	reservas3 "github.com/andr2116d/puriy/backend/internal/reserva/s3"
	reservavalkey "github.com/andr2116d/puriy/backend/internal/reserva/valkey"
)

const (
	tiempoDeApagado   = 10 * time.Second
	esperaLlavesDeAWS = 5 * time.Second
	// pausaParaReconectarCache es cuánto se espera entre un intento y otro de conectar a Valkey.
	pausaParaReconectarCache = 5 * time.Second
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

	viajes, valkeyConectado, cerrarCache := viajesDeLaBusqueda(ctx, pool, config.cache)
	defer cerrarCache()
	buscador := busquedaaplicacion.NuevoBuscador(viajes, time.Now)
	reserva, err := serviciosDeReserva(ctx, pool, config, valkeyConectado)
	if err != nil {
		return err
	}
	cuentas, err := serviciosDeCuentas(ctx, pool, config, valkeyConectado)
	if err != nil {
		return err
	}
	// Elegir un servicio lee el precio de la base, sin caché, para que nadie pague un precio viejo.
	eleccion := busquedaaplicacion.NuevaEleccion(busquedapostgres.NuevoRepositorio(pool), time.Now)
	ficha := busquedaaplicacion.NuevaFicha(busquedapostgres.NuevoRepositorio(pool), config.origenFotos)

	puerto := config.puerto
	verificador := cognito.NuevoVerificador(config.emisores, &http.Client{Timeout: esperaLlavesDeAWS}, time.Now)
	servidor := &http.Server{
		Addr: ":" + puerto,
		Handler: nuevoRuteador(aplicacion.NuevaAutorizacion(verificador), programacion, busquedahttp.Servicios{Buscador: buscador, Eleccion: eleccion, Ficha: ficha}, reserva, cuentas,
			servicioDeCaja{casos: cajaaplicacion.NuevaCaja(cajapostgres.NuevoRepositorio(pool), time.Now), origenWeb: config.origenWeb}, config.proxiesConfiables,
			func(ctx context.Context) (basedatos.Revision, error) { return basedatos.Revisar(ctx, pool) }),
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

// viajesDeLaBusqueda pone Valkey delante de la base si hay caché. La conexión se intenta en segundo
// plano: mientras Valkey no responde, la API busca en la base, porque la caché solo alivia la carga.
// También devuelve cómo pedir el cliente de Valkey, que las cuentas comparten, y una función que deja
// de intentar, espera a que el intento termine y cierra el cliente.
func viajesDeLaBusqueda(ctx context.Context, pool *pgxpool.Pool, config *valkey.Configuracion) (busquedaaplicacion.Viajes, func() valkeygo.Client, func()) {
	repositorio := busquedapostgres.NuevoRepositorio(pool)
	if config == nil {
		return repositorio, func() valkeygo.Client { return nil }, func() {}
	}
	cache := valkey.NuevaCache(repositorio)
	ctx, cancelar := context.WithCancel(ctx)
	var intento sync.WaitGroup
	intento.Go(func() {
		cache.Conectar(ctx, func() (valkeygo.Client, error) { return valkey.Conectar(*config) }, pausaParaReconectarCache)
	})
	return cache, cache.Cliente, func() {
		cancelar()
		intento.Wait()
		cache.Cerrar()
	}
}

// serviciosDeReserva arma los apartados y el guardado de los datos de los pasajeros, que se cifran
// con las llaves de KMS antes de llegar a la base.
func serviciosDeReserva(ctx context.Context, pool *pgxpool.Pool, config configuracion, valkeyConectado func() valkeygo.Client) (reservahttp.Servicios, error) {
	aws, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return reservahttp.Servicios{}, fmt.Errorf("leer las credenciales de AWS: %w", err)
	}
	repositorio := reservapostgres.NuevoRepositorio(pool)
	clienteKMS := awskms.NewFromConfig(aws)
	llaves := reservakms.NuevasLlaves(clienteKMS, config.llaveDatos, config.llaveHuella)
	// Valkey cuenta las búsquedas fallidas de cada conexión; sin él, «Mis compras» no busca.
	consultas := reservaaplicacion.NuevasConsultas(repositorio, llaves, reservavalkey.NuevosIntentos(valkeyConectado))
	// El resumen del panel se guarda 5 minutos y una compra nueva o una anulación lo borra.
	resumenes := reservavalkey.NuevosResumenes(valkeyConectado)
	// Los enlaces se firman con el rol de la tarea, que solo lee boletos y PDF de comprobantes.
	firmador := reservas3.NuevoFirmador(awss3.NewFromConfig(aws), config.bucketDocumentos)
	return reservahttp.Servicios{
		Apartados: reservaaplicacion.NuevosApartados(repositorio, time.Now),
		Datos:     reservaaplicacion.NuevosDatos(repositorio, llaves, time.Now),
		// El cobro no mueve dinero: lo responde la pasarela de prueba.
		Pagos: reservaaplicacion.NuevosPagos(repositorio, pasarela.Simulador{}, resumenes, time.Now),
		// La anulación devuelve el dinero por la misma pasarela de prueba y mira en la base si el pasajero ya embarcó.
		Anulaciones: reservaaplicacion.NuevasAnulaciones(repositorio, repositorio, pasarela.Simulador{}, resumenes, time.Now),
		// El agente de embarque escanea contra la misma base: cada boleto embarca una sola vez, y
		// antes la llave de los boletos verifica la firma de su QR.
		Escaneos:  reservaaplicacion.NuevosEscaneos(repositorio, boletokms.NuevaFirma(clienteKMS, config.llaveFirma), time.Now),
		Consultas: consultas,
		// «Mis viajes» lee de la misma base solo lo de quien tiene sesión.
		Viajes: reservaaplicacion.NuevosMisViajes(repositorio, time.Now),
		// El resumen sale de los mismos viajes y Valkey lo guarda 5 minutos.
		Resumen: reservaaplicacion.NuevoMiResumen(repositorio, resumenes, time.Now),
		// Los pasajeros frecuentes salen de las ventas de la cuenta y se descifran con la misma llave.
		Pasajeros: reservaaplicacion.NuevosMisPasajeros(repositorio, llaves),
		Descargas: reservaaplicacion.NuevasDescargas(repositorio, firmador, consultas),
		// El agente cobra en la terminal o manda un enlace de pago, que sale del mismo remitente que los
		// demás correos. El secreto del enlace es lo único que abre esa compra.
		Mostrador: reservaaplicacion.NuevoMostrador(repositorio, llaves,
			correoses.NuevoCartero(sesv2.NewFromConfig(aws), config.cuentas.remitente, config.cuentas.configuracion),
			config.origenWeb, secretoDeEnlace, time.Now),
	}, nil
}

// secretoDeEnlace tiene unos 260 bits al azar y el largo que la API acepta para quien compra sin cuenta.
func secretoDeEnlace() string { return rand.Text() + rand.Text() }

// serviciosDeCuentas arma la creación de cuentas: Cognito guarda la contraseña, SES manda el código
// y Valkey lo guarda 15 minutos. Sin Valkey las cuentas responden que no están disponibles.
func serviciosDeCuentas(ctx context.Context, pool *pgxpool.Pool, config configuracion, valkeyConectado func() valkeygo.Client) (cuentahttp.Cuentas, error) {
	aws, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("leer las credenciales de AWS: %w", err)
	}
	cuentas := config.cuentas
	puertos := cuentaaplicacion.Puertos{
		Identidad: cuentacognito.NuevaIdentidad(cip.NewFromConfig(aws), cuentas.grupoPasajeros, cuentas.clientePasajeros),
		Registros: cuentapostgres.NuevoRepositorio(pool),
		Llaves:    reservakms.NuevasLlaves(awskms.NewFromConfig(aws), config.llaveDatos, config.llaveHuella),
		Codigos:   cuentavalkey.NuevosCodigos(valkeyConectado),
		Cartero:   cuentases.NuevoCartero(sesv2.NewFromConfig(aws), cuentas.remitente, cuentas.configuracion),
	}
	return cuentaaplicacion.NuevasCuentas(puertos, rand.Reader, time.Now), nil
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
