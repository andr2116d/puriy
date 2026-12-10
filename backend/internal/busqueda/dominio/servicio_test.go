package dominio_test

import (
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

func TestServicioAgotado(t *testing.T) {
	pruebas := []struct {
		nombre string
		libres int
		quiere bool
	}{
		{nombre: "con asientos libres en el tramo", libres: 3},
		{nombre: "sin asientos libres en el tramo", libres: 0, quiere: true},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			servicio := dominio.ServicioDelViaje{TipoAsiento: "Cama 160°", AsientosLibres: p.libres}
			if obtenido := servicio.Agotado(); obtenido != p.quiere {
				t.Errorf("Agotado() con %d libres = %v, quiere %v", p.libres, obtenido, p.quiere)
			}
		})
	}
}

func TestDetalleViajeSePuedeComprar(t *testing.T) {
	sube := time.Date(2026, 12, 10, 20, 0, 0, 0, dominio.ZonaLima())
	detalle := dominio.DetalleViaje{Sube: dominio.Parada{Orden: 2, Ciudad: "Trujillo", Hora: sube}}
	pruebas := []struct {
		nombre string
		ahora  time.Time
		quiere bool
	}{
		{nombre: "faltan más de 30 minutos", ahora: sube.Add(-31 * time.Minute), quiere: true},
		{nombre: "faltan justo 30 minutos", ahora: sube.Add(-30 * time.Minute)},
		{nombre: "el bus ya pasó", ahora: sube.Add(time.Minute)},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if obtenido := detalle.SePuedeComprar(p.ahora); obtenido != p.quiere {
				t.Errorf("SePuedeComprar(%s) = %v, quiere %v", p.ahora.Format(time.TimeOnly), obtenido, p.quiere)
			}
		})
	}
}
