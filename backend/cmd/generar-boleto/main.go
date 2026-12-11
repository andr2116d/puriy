// La Lambda generar-boleto arma el PDF de cada pasajero de una venta confirmada, con su QR firmado,
// y lo guarda en el bucket de documentos.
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
	"github.com/andr2116d/puriy/backend/internal/boleto/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/boleto/cola"
	"github.com/andr2116d/puriy/backend/internal/boleto/impreso"
	boletokms "github.com/andr2116d/puriy/backend/internal/boleto/kms"
	"github.com/andr2116d/puriy/backend/internal/boleto/postgres"
	"github.com/andr2116d/puriy/backend/internal/comprobante/s3"
	reservakms "github.com/andr2116d/puriy/backend/internal/reserva/kms"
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
	clienteKMS := awskms.NewFromConfig(aws)
	// La llave de huellas no se usa aquí: el boleto solo descifra los datos del pasajero.
	llaves := reservakms.NuevasLlaves(clienteKMS, configuracion.llaveDatos, "")
	generador := aplicacion.NuevoGenerador(
		postgres.NuevoRepositorio(pool), llaves, boletokms.NuevaFirma(clienteKMS, configuracion.llaveFirma),
		impreso.Dibujante{}, s3.NuevoAlmacen(awss3.NewFromConfig(aws), configuracion.bucket), time.Now,
	)
	return cola.NuevoManejador(generador), nil
}
