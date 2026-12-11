// La Lambda conciliar-pagos resuelve cada 5 minutos los pagos que siguen en curso o en revisión,
// consultando su cobro a la pasarela. EventBridge Scheduler la invoca.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/andr2116d/puriy/backend/internal/reserva/conciliador"
)

type conciliacion interface {
	Conciliar(ctx context.Context) (atrasados int, err error)
}

type manejador struct {
	conciliacion conciliacion
	registro     *slog.Logger
}

// Manejar registra siempre cuántos pagos siguen sin resolver pasado el plazo: un filtro de logs los
// cuenta y alerta al supervisor. Un pago que falló se devuelve como error, para la alarma de errores
// de la función; la próxima vuelta lo intenta otra vez.
func (m manejador) Manejar(ctx context.Context) error {
	atrasados, err := m.conciliacion.Conciliar(ctx)
	m.registro.InfoContext(ctx, "conciliación terminada", "atrasados", atrasados)
	return err
}

func main() {
	registro := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(registro)

	conciliacion, err := conciliador.Armar(context.Background(), os.Getenv)
	if err != nil {
		slog.Error("la función no pudo arrancar", "error", err)
		os.Exit(1)
	}
	lambda.Start(manejador{conciliacion: conciliacion, registro: registro}.Manejar)
}
