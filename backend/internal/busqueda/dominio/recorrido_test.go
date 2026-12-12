package dominio_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

func paradasLimaTumbes() []dominio.Parada {
	sale := time.Date(2026, 12, 10, 20, 0, 0, 0, dominio.ZonaLima())
	ciudades := []string{"Lima", "Trujillo", "Chiclayo", "Piura", "Tumbes"}
	minutos := []int{0, 540, 780, 990, 1290}
	paradas := make([]dominio.Parada, len(ciudades))
	for i, ciudad := range ciudades {
		paradas[i] = dominio.Parada{Orden: i + 1, Ciudad: ciudad, Terminal: "Terminal " + ciudad, Hora: sale.Add(time.Duration(minutos[i]) * time.Minute)}
	}
	return paradas
}

func TestMarcarRecorrido(t *testing.T) {
	t.Run("en un Trujillo a Chiclayo dentro de Lima a Tumbes marca dónde sube y dónde baja", func(t *testing.T) {
		recorrido, err := dominio.MarcarRecorrido(paradasLimaTumbes(), 2, 3)
		if err != nil {
			t.Fatalf("MarcarRecorrido() = %v, quiere nil", err)
		}

		var marcas []string
		for _, parada := range recorrido {
			marca := ""
			if parada.Sube {
				marca = "sube"
			}
			if parada.Baja {
				marca = "baja"
			}
			marcas = append(marcas, parada.Ciudad+":"+marca)
		}
		if diff := cmp.Diff([]string{"Lima:", "Trujillo:sube", "Chiclayo:baja", "Piura:", "Tumbes:"}, marcas); diff != "" {
			t.Errorf("marcas (-quiere +tiene):\n%s", diff)
		}
	})

	t.Run("deja todas las paradas con su hora", func(t *testing.T) {
		paradas := paradasLimaTumbes()
		recorrido, _ := dominio.MarcarRecorrido(paradas, 2, 3)

		if len(recorrido) != 5 || !recorrido[4].Hora.Equal(paradas[4].Hora) {
			t.Errorf("recorrido = %+v, quiere las 5 paradas con su hora", recorrido)
		}
	})

	pruebas := []struct {
		nombre     string
		sube, baja int
	}{
		{nombre: "sube después de bajar", sube: 3, baja: 2},
		{nombre: "sube y baja en la misma parada", sube: 2, baja: 2},
		{nombre: "baja en una parada que la ruta no tiene", sube: 2, baja: 9},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if _, err := dominio.MarcarRecorrido(paradasLimaTumbes(), p.sube, p.baja); !errors.Is(err, dominio.ErrViajeNoEncontrado) {
				t.Errorf("MarcarRecorrido(%d, %d) = %v, quiere %v", p.sube, p.baja, err, dominio.ErrViajeNoEncontrado)
			}
		})
	}
}
