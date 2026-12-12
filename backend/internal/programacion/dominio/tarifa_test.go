package dominio_test

import (
	"errors"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

// Lima (1), Trujillo (2), Chiclayo (3) y Tumbes (4) son las paradas de la ruta en orden.
func TestTarifarioPrecio(t *testing.T) {
	tarifario, err := dominio.NuevoTarifario([]dominio.Tarifa{
		{Tramo: dominio.Tramo{Origen: 1, Destino: 4}, TipoAsiento: "Cama 160°", PrecioCentimos: 15000},
		{Tramo: dominio.Tramo{Origen: 2, Destino: 3}, TipoAsiento: "Cama 160°", PrecioCentimos: 4500},
		{Tramo: dominio.Tramo{Origen: 2, Destino: 3}, TipoAsiento: "Semicama", PrecioCentimos: 3500},
	})
	if err != nil {
		t.Fatalf("NuevoTarifario() = %v, quiere nil", err)
	}

	pruebas := []struct {
		nombre string
		tramo  dominio.Tramo
		tipo   string
		quiere int64
		error  error
	}{
		{nombre: "el tramo usa su propia tarifa y no la de toda la ruta", tramo: dominio.Tramo{Origen: 2, Destino: 3}, tipo: "Cama 160°", quiere: 4500},
		{nombre: "cada tipo de asiento tiene su precio", tramo: dominio.Tramo{Origen: 2, Destino: 3}, tipo: "Semicama", quiere: 3500},
		{nombre: "toda la ruta usa la tarifa de punta a punta", tramo: dominio.Tramo{Origen: 1, Destino: 4}, tipo: "Cama 160°", quiere: 15000},
		{nombre: "un tramo sin tarifa no se vende con otra", tramo: dominio.Tramo{Origen: 2, Destino: 4}, tipo: "Cama 160°", error: dominio.ErrSinTarifa},
		{nombre: "un tipo de asiento sin tarifa no se vende", tramo: dominio.Tramo{Origen: 1, Destino: 4}, tipo: "Semicama", error: dominio.ErrSinTarifa},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			precio, err := tarifario.Precio(p.tramo, p.tipo)
			if !errors.Is(err, p.error) || precio != p.quiere {
				t.Errorf("Precio(%v, %q) = (%d, %v), quiere (%d, %v)", p.tramo, p.tipo, precio, err, p.quiere, p.error)
			}
		})
	}
}

func TestNuevoTarifario(t *testing.T) {
	pruebas := []struct {
		nombre  string
		tarifas []dominio.Tarifa
	}{
		{nombre: "precio en cero", tarifas: []dominio.Tarifa{{Tramo: dominio.Tramo{Origen: 1, Destino: 2}, TipoAsiento: "Semicama"}}},
		{nombre: "tramo hacia atrás", tarifas: []dominio.Tarifa{{Tramo: dominio.Tramo{Origen: 3, Destino: 2}, TipoAsiento: "Semicama", PrecioCentimos: 100}}},
		{nombre: "tramo que empieza antes de la primera parada", tarifas: []dominio.Tarifa{{Tramo: dominio.Tramo{Origen: 0, Destino: 2}, TipoAsiento: "Semicama", PrecioCentimos: 100}}},
		{nombre: "sin tipo de asiento", tarifas: []dominio.Tarifa{{Tramo: dominio.Tramo{Origen: 1, Destino: 2}, PrecioCentimos: 100}}},
		{nombre: "el mismo tramo y tipo dos veces", tarifas: []dominio.Tarifa{
			{Tramo: dominio.Tramo{Origen: 1, Destino: 2}, TipoAsiento: "Semicama", PrecioCentimos: 100},
			{Tramo: dominio.Tramo{Origen: 1, Destino: 2}, TipoAsiento: "Semicama", PrecioCentimos: 200},
		}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if _, err := dominio.NuevoTarifario(p.tarifas); !errors.Is(err, dominio.ErrTarifaInvalida) {
				t.Errorf("NuevoTarifario(%v) = %v, quiere %v", p.tarifas, err, dominio.ErrTarifaInvalida)
			}
		})
	}
}
