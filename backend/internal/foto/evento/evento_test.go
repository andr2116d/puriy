package evento_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/foto/dominio"
	"github.com/andr2116d/puriy/backend/internal/foto/evento"
)

type redimensionadorEnMemoria struct {
	claves  []string
	errores map[string]error
}

func (r *redimensionadorEnMemoria) Redimensionar(_ context.Context, clave string) error {
	r.claves = append(r.claves, clave)
	return r.errores[clave]
}

func eventoS3(claves ...string) events.S3Event {
	var e events.S3Event
	for _, clave := range claves {
		e.Records = append(e.Records, events.S3EventRecord{S3: events.S3Entity{
			Bucket: events.S3Bucket{Name: "puriy-project-dev-medios"},
			Object: events.S3Object{Key: clave},
		}})
	}
	return e
}

func TestManejarRedimensionaCadaFoto(t *testing.T) {
	r := &redimensionadorEnMemoria{}

	err := evento.NuevoManejador(r).Manejar(t.Context(), eventoS3("originales/buses/ABC-123/frente.png", "originales/buses/ABC-123/foto+del+salon%C3%B3n.jpg"))

	if err != nil {
		t.Fatalf("Manejar() = %v", err)
	}
	quiere := []string{"originales/buses/ABC-123/frente.png", "originales/buses/ABC-123/foto del salonón.jpg"}
	if diff := cmp.Diff(quiere, r.claves); diff != "" {
		t.Errorf("claves redimensionadas (-quiere +obtenido):\n%s", diff)
	}
}

func TestManejarSinRegistros(t *testing.T) {
	r := &redimensionadorEnMemoria{}

	if err := evento.NuevoManejador(r).Manejar(t.Context(), events.S3Event{}); err != nil {
		t.Errorf("Manejar(evento vacío) = %v, quiere nil", err)
	}
	if len(r.claves) != 0 {
		t.Errorf("Manejar(evento vacío) redimensionó %v", r.claves)
	}
}

func TestManejarNoReintentaLasFotosQueNoSirven(t *testing.T) {
	for _, errFoto := range []error{dominio.ErrNoEsOriginal, dominio.ErrFormatoNoSoportado, dominio.ErrFotoDemasiadoGrande} {
		t.Run(errFoto.Error(), func(t *testing.T) {
			r := &redimensionadorEnMemoria{errores: map[string]error{"originales/mala.png": fmt.Errorf("abrir: %w", errFoto)}}

			err := evento.NuevoManejador(r).Manejar(t.Context(), eventoS3("originales/mala.png", "originales/buena.png"))

			if err != nil {
				t.Errorf("Manejar() = %v, quiere nil: reintentar no arregla una foto que no sirve", err)
			}
			if len(r.claves) != 2 {
				t.Errorf("Manejar() redimensionó %v, quiere seguir con la foto buena", r.claves)
			}
		})
	}
}

func TestManejarDevuelveLasFallasQueSePuedenReintentar(t *testing.T) {
	errCaido := errors.New("S3 no responde")
	r := &redimensionadorEnMemoria{errores: map[string]error{"originales/una.png": errCaido}}

	err := evento.NuevoManejador(r).Manejar(t.Context(), eventoS3("originales/una.png", "originales/otra.png"))

	if !errors.Is(err, errCaido) {
		t.Errorf("Manejar() = %v, quiere %v para que Lambda reintente", err, errCaido)
	}
	if len(r.claves) != 2 {
		t.Errorf("Manejar() redimensionó %v, quiere intentar todas las fotos del evento", r.claves)
	}
}

func TestManejarIgnoraUnaClaveMalEscrita(t *testing.T) {
	r := &redimensionadorEnMemoria{}

	err := evento.NuevoManejador(r).Manejar(t.Context(), eventoS3("originales/%zz.png"))

	if err != nil {
		t.Errorf("Manejar() = %v, quiere nil: una clave que no se puede leer no mejora al reintentar", err)
	}
	if len(r.claves) != 0 {
		t.Errorf("Manejar() redimensionó %v, quiere ninguna", r.claves)
	}
}
