// La Lambda generar-manifiesto cierra cada 5 minutos el embarque de las salidas cuyo bus ya pasó por
// la última parada donde se sube, arma el manifiesto de quienes subieron y lo guarda en PDF en el
// bucket de documentos. EventBridge Scheduler la invoca.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	awskms "github.com/aws/aws-sdk-go-v2/service/kms"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
	"github.com/andr2116d/puriy/backend/internal/comprobante/s3"
	"github.com/andr2116d/puriy/backend/internal/manifiesto/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/kms"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

// Cierre cierra el embarque de las salidas que ya pasaron y guarda sus manifiestos.
type Cierre interface {
	CerrarVencidos(ctx context.Context) error
}

type manejador struct {
	cierre Cierre
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	manejador, err := construir(context.Background(), os.Getenv)
	if err != nil {
		slog.Error("la función no pudo arrancar", "error", err)
		os.Exit(1)
	}
	lambda.Start(manejador.Manejar)
}

// construir conecta todo una sola vez, antes de la primera invocación: el pool de la base y los
// clientes de AWS se reutilizan entre invocaciones.
func construir(ctx context.Context, variable func(string) string) (manejador, error) {
	configuracion, err := leerConfiguracion(variable)
	if err != nil {
		return manejador{}, err
	}
	nube, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return manejador{}, fmt.Errorf("configurar el cliente de AWS: %w", err)
	}
	pool, err := basedatos.ConectarComoTarea(ctx, configuracion.base)
	if err != nil {
		return manejador{}, err
	}
	// La llave de huellas no se usa aquí: el manifiesto solo descifra.
	llaves := kms.NuevasLlaves(awskms.NewFromConfig(nube), configuracion.llaveDatos, "")
	repositorio := postgres.NuevoRepositorio(pool)
	armador := aplicacion.NuevoArmador(repositorio, llaves)
	almacen := s3.NuevoAlmacen(awss3.NewFromConfig(nube), configuracion.bucket)
	generador := aplicacion.NuevoGenerador(armador, almacen)
	return manejador{cierre: aplicacion.NuevoCierre(repositorio, generador, time.Now)}, nil
}

// Manejar atiende el horario que la invoca cada 5 minutos. Si algo falla devuelve el error, para
// la alarma de errores de la función; lo que quedó pendiente se intenta en la siguiente vuelta.
func (m manejador) Manejar(ctx context.Context) error {
	return m.cierre.CerrarVencidos(ctx)
}
