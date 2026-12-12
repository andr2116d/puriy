package dominio_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

func enLima(t *testing.T, texto string) time.Time {
	t.Helper()
	instante, err := time.ParseInLocation("2006-01-02 15:04", texto, dominio.ZonaLima())
	if err != nil {
		t.Fatalf("leer la hora %q: %v", texto, err)
	}
	return instante
}

func TestNuevaBusqueda(t *testing.T) {
	ahora := enLima(t, "2026-12-09 19:35")

	pruebas := []struct {
		nombre  string
		origen  string
		destino string
		fecha   string
		quiere  error
	}{
		{nombre: "hoy", origen: "Trujillo", destino: "Chiclayo", fecha: "2026-12-09"},
		{nombre: "el último de los 90 días", origen: "Trujillo", destino: "Chiclayo", fecha: "2027-03-09"},
		{nombre: "ayer", origen: "Trujillo", destino: "Chiclayo", fecha: "2026-12-08", quiere: dominio.ErrFechaPasada},
		{nombre: "más allá de los 90 días", origen: "Trujillo", destino: "Chiclayo", fecha: "2027-03-10", quiere: dominio.ErrFechaLejana},
		{nombre: "fecha que no es fecha", origen: "Trujillo", destino: "Chiclayo", fecha: "09/12/2026", quiere: dominio.ErrFechaInvalida},
		{nombre: "mismo origen y destino", origen: "Lima", destino: "Lima", fecha: "2026-12-10", quiere: dominio.ErrMismaCiudad},
		{nombre: "mismo origen y destino con otras mayúsculas", origen: "lima", destino: "LIMA", fecha: "2026-12-10", quiere: dominio.ErrMismaCiudad},
		{nombre: "sin origen", destino: "Lima", fecha: "2026-12-10", quiere: dominio.ErrFaltaCiudad},
		{nombre: "sin destino", origen: "Lima", fecha: "2026-12-10", quiere: dominio.ErrFaltaCiudad},
		{nombre: "un origen más largo que cualquier ciudad", origen: strings.Repeat("a", 61), destino: "Lima", fecha: "2026-12-10", quiere: dominio.ErrCiudadInvalida},
		{nombre: "un destino más largo que cualquier ciudad", origen: "Lima", destino: strings.Repeat("ñ", 61), fecha: "2026-12-10", quiere: dominio.ErrCiudadInvalida},
		{nombre: "una ciudad con el largo máximo", origen: strings.Repeat("ñ", 60), destino: "Lima", fecha: "2026-12-10"},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			_, err := dominio.NuevaBusqueda(p.origen, p.destino, p.fecha, ahora)
			if !errors.Is(err, p.quiere) {
				t.Errorf("NuevaBusqueda(%q, %q, %q) = %v, quiere %v", p.origen, p.destino, p.fecha, err, p.quiere)
			}
		})
	}
}

func TestBusquedaDia(t *testing.T) {
	ahora := enLima(t, "2026-12-09 10:00")
	busqueda, err := dominio.NuevaBusqueda("Trujillo", "Chiclayo", "2026-12-10", ahora)
	if err != nil {
		t.Fatalf("NuevaBusqueda() = %v", err)
	}

	desde, hasta := busqueda.Dia()

	if quiere := enLima(t, "2026-12-10 00:00"); !desde.Equal(quiere) {
		t.Errorf("Dia() desde = %v, quiere %v", desde, quiere)
	}
	if quiere := enLima(t, "2026-12-11 00:00"); !hasta.Equal(quiere) {
		t.Errorf("Dia() hasta = %v, quiere %v", hasta, quiere)
	}
}
