package dominio

import (
	"testing"
	"time"
)

func TestNuevoOrdenaLasFilasPorAsiento(t *testing.T) {
	entrada := []Fila{
		{Asiento: 12, Nombre: "Quispe Rojas, Ana"},
		{Asiento: 3, Nombre: "Paz Soto, Luis"},
		{Asiento: 7, Nombre: "Vega Ruiz, Marta"},
	}

	m := Nuevo(5, "Lima - Trujillo", time.Date(2026, 12, 12, 22, 0, 0, 0, time.UTC), entrada)

	var asientos []int
	for _, f := range m.Filas {
		asientos = append(asientos, f.Asiento)
	}
	if len(asientos) != 3 || asientos[0] != 3 || asientos[1] != 7 || asientos[2] != 12 {
		t.Fatalf("las filas salieron en %v, se esperaba [3 7 12]", asientos)
	}
	if entrada[0].Asiento != 12 {
		t.Fatalf("la lista que se recibió cambió de orden")
	}
}

func TestNuevoSinEmbarcadosDejaUnManifiestoVacio(t *testing.T) {
	m := Nuevo(5, "Lima - Trujillo", time.Date(2026, 12, 12, 22, 0, 0, 0, time.UTC), nil)

	if m.SalidaID != 5 || len(m.Filas) != 0 {
		t.Fatalf("se esperaba un manifiesto vacío de la salida 5, salió %+v", m)
	}
}
