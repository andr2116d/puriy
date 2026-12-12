package dominio_test

import (
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

func viajeQueSale(t *testing.T, hora string) dominio.Viaje {
	t.Helper()
	sale := enLima(t, hora)
	return dominio.Viaje{
		SalidaID: 1,
		Sube:     dominio.Parada{Orden: 2, Ciudad: "Trujillo", Terminal: "Terminal Trujillo", Hora: sale},
		Baja:     dominio.Parada{Orden: 3, Ciudad: "Chiclayo", Terminal: "Terminal Chiclayo", Hora: sale.Add(4 * time.Hour)},
		Servicios: []dominio.Servicio{
			{TipoAsiento: "Cama 160°", PrecioCentimos: 4300},
			{TipoAsiento: "Cama 140°", PrecioCentimos: 3400},
		},
		AsientosLibres: 52,
	}
}

func TestViajeSePuedeComprar(t *testing.T) {
	viaje := viajeQueSale(t, "2026-12-09 20:00")

	pruebas := []struct {
		nombre string
		ahora  string
		quiere bool
	}{
		{nombre: "a las 19:35 ya no aparece", ahora: "2026-12-09 19:35", quiere: false},
		{nombre: "justo 30 minutos antes ya no aparece", ahora: "2026-12-09 19:30", quiere: false},
		{nombre: "31 minutos antes aparece", ahora: "2026-12-09 19:29", quiere: true},
		{nombre: "después de salir no aparece", ahora: "2026-12-09 20:10", quiere: false},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if obtenido := viaje.SePuedeComprar(enLima(t, p.ahora)); obtenido != p.quiere {
				t.Errorf("SePuedeComprar(%s) = %v, quiere %v", p.ahora, obtenido, p.quiere)
			}
		})
	}
}

func TestViajeDuracion(t *testing.T) {
	viaje := viajeQueSale(t, "2026-12-09 23:00")

	if obtenido := viaje.Duracion(); obtenido != 4*time.Hour {
		t.Errorf("Duracion() = %v, quiere 4h", obtenido)
	}
}

func TestViajePrecioDesde(t *testing.T) {
	viaje := viajeQueSale(t, "2026-12-09 20:00")

	if obtenido := viaje.PrecioDesde(); obtenido != 3400 {
		t.Errorf("PrecioDesde() = %d, quiere el más barato de sus servicios, 3400", obtenido)
	}
}

func TestSeVende(t *testing.T) {
	sube := enLima(t, "2027-01-10 20:00")

	if !dominio.SeVende(sube, enLima(t, "2027-01-10 19:29")) {
		t.Error("SeVende() a 31 minutos = false, quiere true")
	}
	if dominio.SeVende(sube, enLima(t, "2027-01-10 19:30")) {
		t.Error("SeVende() a 30 minutos = true, quiere false")
	}
}
