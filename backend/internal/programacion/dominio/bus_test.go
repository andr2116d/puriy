package dominio_test

import (
	"errors"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

func TestRevisarCambioDeBus(t *testing.T) {
	asientos := func(hasta int) []int {
		numeros := make([]int, hasta)
		for i := range numeros {
			numeros[i] = i + 1
		}
		return numeros
	}

	pruebas := []struct {
		nombre   string
		nuevoBus []int
		vendidos []int
		error    error
	}{
		{nombre: "un bus de 36 asientos no recibe el 40 vendido", nuevoBus: asientos(36), vendidos: []int{12, 40}, error: dominio.ErrFaltanAsientosVendidos},
		{nombre: "un bus con todos los vendidos sirve", nuevoBus: asientos(40), vendidos: []int{12, 40}},
		{nombre: "sin ventas sirve cualquier bus", nuevoBus: asientos(36)},
		{nombre: "un asiento vendido en dos tramos se busca una vez", nuevoBus: asientos(36), vendidos: []int{12, 12}},
		{nombre: "un bus sin asientos no recibe ninguna venta", vendidos: []int{1}, error: dominio.ErrFaltanAsientosVendidos},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if err := dominio.RevisarCambioDeBus(p.nuevoBus, p.vendidos); !errors.Is(err, p.error) {
				t.Errorf("RevisarCambioDeBus(%d asientos, %v) = %v, quiere %v", len(p.nuevoBus), p.vendidos, err, p.error)
			}
		})
	}
}
