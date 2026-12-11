// La Lambda confirmar-cuenta crea el perfil del pasajero cuando Cognito confirma su cuenta y deja
// guardado el aviso CuentaConfirmada para el trabajador.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	awskms "github.com/aws/aws-sdk-go-v2/service/kms"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
	"github.com/andr2116d/puriy/backend/internal/cuenta/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/cuenta/disparador"
	"github.com/andr2116d/puriy/backend/internal/cuenta/postgres"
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

// construir conecta la base y KMS una sola vez, antes de la primera invocación.
func construir(ctx context.Context, variable func(string) string) (*disparador.Manejador, error) {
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
	// La llave de huellas no se usa aquí: la API ya calculó la huella del documento.
	llaves := kms.NuevasLlaves(awskms.NewFromConfig(aws), configuracion.llaveDatos, "")
	return disparador.NuevoManejador(aplicacion.NuevaConfirmacion(postgres.NuevoRepositorio(pool), llaves)), nil
}
