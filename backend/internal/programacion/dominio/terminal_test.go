package dominio_test

import (
	"errors"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

func TestRevisarCambioDeTerminal(t *testing.T) {
	lima := dominio.Terminal{ID: 1, Nombre: "Terminal Lima", Ciudad: "Lima"}
	pruebas := []struct {
		nombre string
		nueva  dominio.Terminal
		quiere error
	}{
		{nombre: "otra terminal de la misma ciudad", nueva: dominio.Terminal{ID: 2, Nombre: "Terminal Lima Norte", Ciudad: "Lima"}},
		{nombre: "una terminal de otra ciudad", nueva: dominio.Terminal{ID: 3, Nombre: "Terminal Ica", Ciudad: "Ica"}, quiere: dominio.ErrOtraCiudad},
		{nombre: "la ciudad se compara sin importar mayúsculas", nueva: dominio.Terminal{ID: 4, Nombre: "Terminal Sur", Ciudad: "LIMA"}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if err := dominio.RevisarCambioDeTerminal(lima, p.nueva); !errors.Is(err, p.quiere) {
				t.Errorf("RevisarCambioDeTerminal(Lima, %s) = %v, quiere %v", p.nueva.Ciudad, err, p.quiere)
			}
		})
	}
}
