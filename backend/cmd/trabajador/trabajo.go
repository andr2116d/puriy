package main

import (
	"context"
	"log/slog"
	"time"
)

// trabajar publica los eventos pendientes hasta que el contexto se cancela. Mientras encuentre
// eventos sigue sin esperar; si no hay o algo falla, espera antes de volver a mirar, así una caída
// de SNS o de la base no se convierte en un bucle que satura los logs.
func trabajar(ctx context.Context, publicar func(context.Context) (int, error), espera time.Duration) error {
	for {
		publicados, err := publicar(ctx)
		if err != nil {
			slog.ErrorContext(ctx, "no se pudieron publicar los eventos", "error", err, "publicados", publicados)
		} else if publicados > 0 {
			slog.InfoContext(ctx, "eventos publicados", "cantidad", publicados)
			continue
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(espera):
		}
	}
}

// repetir corre la tarea de inmediato y después cada vez que pasa la espera, aunque falle, hasta que
// el contexto se cancela.
func repetir(ctx context.Context, espera time.Duration, tarea func(context.Context) error) {
	for ctx.Err() == nil {
		if err := tarea(ctx); err != nil {
			slog.ErrorContext(ctx, "falló la tarea periódica", "error", err)
		}
		select {
		case <-ctx.Done():
		case <-time.After(espera):
		}
	}
}
