// La Lambda generar-manifiesto cierra el embarque de una salida cuando EventBridge Scheduler la invoca.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"

	"github.com/aws/aws-lambda-go/lambda"
)

// Evento es lo que el horario de la salida envía al invocar la función.
type Evento struct {
	SalidaID string `json:"salida_id"`
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	lambda.Start(Manejar)
}

// Manejar recibe el cierre programado de una salida. Por ahora solo valida el evento y lo deja en el
// registro; generar el PDF del manifiesto llega cuando el núcleo exponga los embarcados.
func Manejar(ctx context.Context, evento Evento) error {
	if strings.TrimSpace(evento.SalidaID) == "" {
		return errors.New("el evento no trae salida_id")
	}
	slog.InfoContext(ctx, "cierre de embarque recibido", "salidaID", evento.SalidaID)
	return nil
}
