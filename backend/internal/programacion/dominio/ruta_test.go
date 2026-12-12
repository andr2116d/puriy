package dominio_test

import (
	"errors"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

func TestNuevaRuta(t *testing.T) {
	t.Run("dura la suma de los tiempos entre paradas", func(t *testing.T) {
		ruta, err := dominio.NuevaRuta("Lima - Chiclayo", []dominio.Parada{
			{Terminal: "Terminal Lima"},
			{Terminal: "Terminal Trujillo", MinutosDesdeAnterior: 540},
			{Terminal: "Terminal Chiclayo", MinutosDesdeAnterior: 240},
		})
		if err != nil {
			t.Fatalf("NuevaRuta() = %v, quiere nil", err)
		}
		if quiere := 13 * time.Hour; ruta.Duracion() != quiere {
			t.Errorf("Duracion() = %v, quiere %v", ruta.Duracion(), quiere)
		}
	})

	pruebas := []struct {
		nombre  string
		paradas []dominio.Parada
	}{
		{nombre: "una sola parada", paradas: []dominio.Parada{{Terminal: "Terminal Lima"}}},
		{nombre: "la primera parada con minutos", paradas: []dominio.Parada{{Terminal: "Terminal Lima", MinutosDesdeAnterior: 10}, {Terminal: "Terminal Ica", MinutosDesdeAnterior: 300}}},
		{nombre: "una parada siguiente sin minutos", paradas: []dominio.Parada{{Terminal: "Terminal Lima"}, {Terminal: "Terminal Ica"}}},
		{nombre: "la misma terminal dos veces", paradas: []dominio.Parada{{Terminal: "Terminal Lima"}, {Terminal: "Terminal Lima", MinutosDesdeAnterior: 60}}},
		{nombre: "una parada sin terminal", paradas: []dominio.Parada{{Terminal: "Terminal Lima"}, {MinutosDesdeAnterior: 60}}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if _, err := dominio.NuevaRuta("Lima - Ica", p.paradas); !errors.Is(err, dominio.ErrRutaInvalida) {
				t.Errorf("NuevaRuta(%v) = %v, quiere %v", p.paradas, err, dominio.ErrRutaInvalida)
			}
		})
	}

	t.Run("sin nombre", func(t *testing.T) {
		if _, err := dominio.NuevaRuta("", []dominio.Parada{{Terminal: "Terminal Lima"}, {Terminal: "Terminal Ica", MinutosDesdeAnterior: 300}}); !errors.Is(err, dominio.ErrRutaInvalida) {
			t.Errorf("NuevaRuta(\"\") = %v, quiere %v", err, dominio.ErrRutaInvalida)
		}
	})
}

func TestRutaTieneTramo(t *testing.T) {
	ruta, err := dominio.NuevaRuta("Lima - Chiclayo", []dominio.Parada{
		{Terminal: "Terminal Lima"},
		{Terminal: "Terminal Trujillo", MinutosDesdeAnterior: 540},
		{Terminal: "Terminal Chiclayo", MinutosDesdeAnterior: 240},
	})
	if err != nil {
		t.Fatalf("NuevaRuta() = %v, quiere nil", err)
	}

	pruebas := []struct {
		tramo  dominio.Tramo
		quiere bool
	}{
		{tramo: dominio.Tramo{Origen: 1, Destino: 3}, quiere: true},
		{tramo: dominio.Tramo{Origen: 2, Destino: 3}, quiere: true},
		{tramo: dominio.Tramo{Origen: 2, Destino: 4}, quiere: false},
		{tramo: dominio.Tramo{Origen: 0, Destino: 2}, quiere: false},
	}
	for _, p := range pruebas {
		if obtenido := ruta.TieneTramo(p.tramo); obtenido != p.quiere {
			t.Errorf("TieneTramo(%v) = %v, quiere %v", p.tramo, obtenido, p.quiere)
		}
	}
}
