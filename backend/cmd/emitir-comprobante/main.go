// La Lambda emitir-comprobante emite ante SUNAT, por medio del proveedor, la boleta o la factura de
// cada venta confirmada y la nota de crédito de cada venta anulada.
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
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
	"github.com/andr2116d/puriy/backend/internal/comprobante/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/comprobante/cola"
	"github.com/andr2116d/puriy/backend/internal/comprobante/postgres"
	"github.com/andr2116d/puriy/backend/internal/comprobante/proveedor"
	"github.com/andr2116d/puriy/backend/internal/comprobante/s3"
	"github.com/andr2116d/puriy/backend/internal/comprobante/secretos"
	"github.com/andr2116d/puriy/backend/internal/comprobante/sqs"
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

// construir conecta todo una sola vez, antes de la primera invocación: el pool de la base, la
// credencial y los clientes de AWS se reutilizan entre lotes.
func construir(ctx context.Context, variable func(string) string) (*cola.Manejador, error) {
	configuracion, err := leerConfiguracion(variable)
	if err != nil {
		return nil, err
	}
	aws, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("configurar el cliente de AWS: %w", err)
	}
	credencial, err := secretos.Credencial(ctx, secretsmanager.NewFromConfig(aws), configuracion.secreto)
	if err != nil {
		return nil, err
	}
	simulado, err := proveedor.NuevoSimulado(credencial, configuracion.proveedorCaido, time.Now)
	if err != nil {
		return nil, err
	}
	pool, err := basedatos.ConectarComoTarea(ctx, configuracion.base)
	if err != nil {
		return nil, err
	}
	// La llave de huellas no se usa aquí: el comprobante solo descifra.
	llaves := kms.NuevasLlaves(awskms.NewFromConfig(aws), configuracion.llaveDatos, "")
	emisor := aplicacion.NuevoEmisor(
		postgres.NuevoRepositorio(pool), llaves, simulado,
		s3.NuevoAlmacen(awss3.NewFromConfig(aws), configuracion.bucket), time.Now,
	)
	return cola.NuevoManejador(emisor, sqs.NuevoPostergador(awssqs.NewFromConfig(aws), configuracion.colaURL)), nil
}
