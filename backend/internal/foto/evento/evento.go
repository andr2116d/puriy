package evento

import (
	"context"
	"errors"
	"log/slog"
	"net/url"

	"github.com/aws/aws-lambda-go/events"

	"github.com/andr2116d/puriy/backend/internal/foto/dominio"
)

type Redimensionador interface {
	Redimensionar(ctx context.Context, clave string) error
}

type Manejador struct {
	redimensionador Redimensionador
}

func NuevoManejador(redimensionador Redimensionador) *Manejador {
	return &Manejador{redimensionador: redimensionador}
}

// Manejar redimensiona cada foto del evento de S3. Solo devuelve un error cuando reintentar puede
// servir, como una falla de S3; así Lambda no repite ni manda a la cola de errores una foto que
// nunca se podrá abrir.
func (m *Manejador) Manejar(ctx context.Context, e events.S3Event) error {
	var fallas []error
	for _, registro := range e.Records {
		// S3 entrega la clave como en una URL: con + en lugar de espacios y las tildes escapadas.
		clave, err := url.QueryUnescape(registro.S3.Object.Key)
		if err != nil {
			slog.WarnContext(ctx, "clave de foto ilegible", "clave", registro.S3.Object.Key, "error", err)
			continue
		}
		err = m.redimensionador.Redimensionar(ctx, clave)
		if esDefinitivo(err) {
			slog.WarnContext(ctx, "foto descartada", "clave", clave, "error", err)
			continue
		}
		if err != nil {
			fallas = append(fallas, err)
		}
	}
	return errors.Join(fallas...)
}

func esDefinitivo(err error) bool {
	return errors.Is(err, dominio.ErrNoEsOriginal) || errors.Is(err, dominio.ErrFormatoNoSoportado) || errors.Is(err, dominio.ErrFotoDemasiadoGrande)
}
