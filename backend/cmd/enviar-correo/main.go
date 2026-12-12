// La Lambda enviar-correo manda a quien compró el correo con los boletos y el comprobante de su
// venta, cuando ya están todos.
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
	"github.com/aws/aws-sdk-go-v2/service/sesv2"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
	boletopostgres "github.com/andr2116d/puriy/backend/internal/boleto/postgres"
	"github.com/andr2116d/puriy/backend/internal/comprobante/s3"
	"github.com/andr2116d/puriy/backend/internal/correo/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/correo/cola"
	"github.com/andr2116d/puriy/backend/internal/correo/postgres"
	"github.com/andr2116d/puriy/backend/internal/correo/ses"
	"github.com/andr2116d/puriy/backend/internal/reserva/kms"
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

// construir conecta todo una sola vez, antes de la primera invocación: el pool de la base y los
// clientes de AWS se reutilizan entre lotes.
func construir(ctx context.Context, variable func(string) string) (*cola.Manejador, error) {
	configuracion, err := leerConfiguracion(variable)
	if err != nil {
		return nil, err
	}
	aws, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("configurar el cliente de AWS: %w", err)
	}
	pool, err := basedatos.ConectarComoTarea(ctx, configuracion.base)
	if err != nil {
		return nil, err
	}
	// La llave de huellas no se usa aquí: el correo solo descifra el contacto y los pasajeros.
	llaves := kms.NuevasLlaves(awskms.NewFromConfig(aws), configuracion.llaveDatos, "")
	envio := aplicacion.NuevoEnvio(
		boletopostgres.NuevoRepositorio(pool), postgres.NuevoRepositorio(pool), llaves,
		s3.NuevoAlmacen(awss3.NewFromConfig(aws), configuracion.bucket),
		ses.NuevoCartero(sesv2.NewFromConfig(aws), configuracion.remitente, configuracion.configuracion), time.Now,
	)
	return cola.NuevoManejador(envio), nil
}
