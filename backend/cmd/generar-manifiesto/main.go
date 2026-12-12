// La Lambda generar-manifiesto cierra el embarque de una salida cuando EventBridge Scheduler la invoca:
// arma el manifiesto de quienes subieron al bus y lo guarda en PDF en el bucket de documentos.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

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

// Evento es lo que el horario de la salida envía al invocar la función.
type Evento struct {
	SalidaID string `json:"salida_id"`
}

// Generador imprime y guarda el manifiesto de una salida.
type Generador interface {
	Generar(ctx context.Context, salidaID int64) error
}

type manejador struct {
	generador Generador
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
	armador := aplicacion.NuevoArmador(postgres.NuevoRepositorio(pool), llaves)
	almacen := s3.NuevoAlmacen(awss3.NewFromConfig(nube), configuracion.bucket)
	return manejador{generador: aplicacion.NuevoGenerador(armador, almacen)}, nil
}

// Manejar recibe el cierre programado de una salida y genera su manifiesto. Si algo falla devuelve
// el error: el horario reintenta y, si no logra invocar la función, deja el aviso en su cola de errores.
func (m manejador) Manejar(ctx context.Context, evento Evento) error {
	texto := strings.TrimSpace(evento.SalidaID)
	if texto == "" {
		return errors.New("el evento no trae salida_id")
	}
	salida, err := strconv.ParseInt(texto, 10, 64)
	if err != nil || salida < 1 {
		return fmt.Errorf("salida_id %q no es el número de una salida", evento.SalidaID)
	}
	if err := m.generador.Generar(ctx, salida); err != nil {
		return fmt.Errorf("generar el manifiesto de la salida %d: %w", salida, err)
	}
	slog.InfoContext(ctx, "manifiesto generado", "salidaID", salida)
	return nil
}
