// La Lambda recibir-aviso-pago atiende los avisos de la pasarela de pagos que la API de avisos deja
// en su cola FIFO, consultando el cobro antes de creerle a cada uno.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/andr2116d/puriy/backend/internal/reserva/avisos"
	"github.com/andr2116d/puriy/backend/internal/reserva/conciliador"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	conciliacion, err := conciliador.Armar(context.Background(), os.Getenv)
	if err != nil {
		slog.Error("la función no pudo arrancar", "error", err)
		os.Exit(1)
	}
	lambda.Start(avisos.NuevoManejador(conciliacion).Manejar)
}
