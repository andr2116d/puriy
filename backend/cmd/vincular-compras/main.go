// La Lambda vincular-compras pasa a cada cuenta nueva las compras que su dueño hizo antes sin
// cuenta, con el mismo correo y el mismo documento.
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
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/cola"
	"github.com/andr2116d/puriy/backend/internal/reserva/kms"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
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

// construir conecta todo una sola vez, antes de la primera invocación: el pool de la base y el
// cliente de KMS se reutilizan entre lotes.
func construir(ctx context.Context, variable func(string) string) (*cola.ManejadorDeCuentas, error) {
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
	// La llave que cifra no se usa aquí: basta la huella para encontrar las compras.
	llaves := kms.NuevasLlaves(awskms.NewFromConfig(aws), "", configuracion.llaveHuella)
	vinculacion := aplicacion.NuevaVinculacion(postgres.NuevoRepositorio(pool), llaves)
	return cola.NuevoManejadorDeCuentas(vinculacion), nil
}
