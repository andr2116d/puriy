package dominio_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

func TestSalidasDiarias(t *testing.T) {
	lima := time.FixedZone("Lima", -5*60*60)
	ahora := time.Date(2027, 1, 1, 9, 0, 0, 0, lima)
	primera := time.Date(2027, 1, 1, 20, 0, 0, 0, lima)

	t.Run("repite la salida a la misma hora cada día", func(t *testing.T) {
		salidas, err := dominio.SalidasDiarias(primera, 3, ahora)
		if err != nil {
			t.Fatalf("SalidasDiarias() = %v, quiere nil", err)
		}
		quiere := []time.Time{primera, primera.AddDate(0, 0, 1), primera.AddDate(0, 0, 2)}
		if diff := cmp.Diff(quiere, salidas); diff != "" {
			t.Errorf("SalidasDiarias() (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("llega hasta 90 días hacia adelante", func(t *testing.T) {
		desdeManiana := time.Date(2027, 1, 2, 9, 0, 0, 0, lima)

		salidas, err := dominio.SalidasDiarias(desdeManiana, 90, ahora)
		if err != nil || len(salidas) != 90 {
			t.Fatalf("SalidasDiarias(90 días) = (%d salidas, %v), quiere (90, nil)", len(salidas), err)
		}
	})

	pruebas := []struct {
		nombre  string
		primera time.Time
		dias    int
		error   error
	}{
		{nombre: "más allá de 90 días", primera: primera, dias: 92, error: dominio.ErrFueraDeLosNoventaDias},
		{nombre: "la última pasa los 90 días por unas horas", primera: time.Date(2027, 1, 2, 10, 0, 0, 0, lima), dias: 90, error: dominio.ErrFueraDeLosNoventaDias},
		{nombre: "ningún día", primera: primera, dias: 0, error: dominio.ErrFueraDeLosNoventaDias},
		{nombre: "la primera ya pasó", primera: time.Date(2027, 1, 1, 8, 0, 0, 0, lima), dias: 2, error: dominio.ErrSalidaPasada},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if _, err := dominio.SalidasDiarias(p.primera, p.dias, ahora); !errors.Is(err, p.error) {
				t.Errorf("SalidasDiarias(%v, %d) = %v, quiere %v", p.primera, p.dias, err, p.error)
			}
		})
	}
}
