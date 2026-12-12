package dominio_test

import (
	"testing"

	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

func TestTramoSeCruza(t *testing.T) {
	limaTrujillo := dominio.Tramo{Origen: 1, Destino: 2}
	pruebas := []struct {
		nombre string
		otro   dominio.Tramo
		quiere bool
	}{
		{nombre: "el mismo tramo", otro: dominio.Tramo{Origen: 1, Destino: 2}, quiere: true},
		{nombre: "uno que lo contiene", otro: dominio.Tramo{Origen: 1, Destino: 3}, quiere: true},
		{nombre: "empieza donde este termina", otro: dominio.Tramo{Origen: 2, Destino: 4}},
		{nombre: "más adelante", otro: dominio.Tramo{Origen: 3, Destino: 4}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if obtenido := limaTrujillo.SeCruza(p.otro); obtenido != p.quiere {
				t.Errorf("SeCruza(%v) = %v, quiere %v", p.otro, obtenido, p.quiere)
			}
			if obtenido := p.otro.SeCruza(limaTrujillo); obtenido != p.quiere {
				t.Errorf("%v.SeCruza(%v) = %v, quiere %v", p.otro, limaTrujillo, obtenido, p.quiere)
			}
		})
	}
}
