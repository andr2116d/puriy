package dominio_test

import (
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

func TestHoraDePresentarse(t *testing.T) {
	pruebas := []struct {
		nombre       string
		sube, quiere time.Time
	}{
		{
			nombre: "una salida de las 20:00 pide presentarse a las 19:30",
			sube:   time.Date(2026, 12, 10, 20, 0, 0, 0, dominio.ZonaLima()),
			quiere: time.Date(2026, 12, 10, 19, 30, 0, 0, dominio.ZonaLima()),
		},
		{
			nombre: "una salida a las 00:15 pide presentarse el día anterior",
			sube:   time.Date(2026, 12, 11, 0, 15, 0, 0, dominio.ZonaLima()),
			quiere: time.Date(2026, 12, 10, 23, 45, 0, 0, dominio.ZonaLima()),
		},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			obtenida := dominio.HoraDePresentarse(dominio.Parada{Orden: 1, Hora: p.sube})
			if !obtenida.Equal(p.quiere) {
				t.Errorf("HoraDePresentarse(%v) = %v, quiere %v", p.sube, obtenida, p.quiere)
			}
		})
	}
}
