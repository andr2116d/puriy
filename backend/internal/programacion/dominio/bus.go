package dominio

import (
	"errors"
	"fmt"
	"slices"
)

// ErrFaltanAsientosVendidos indica que el bus nuevo no tiene un asiento que ya tiene pasajero.
var ErrFaltanAsientosVendidos = errors.New("el bus nuevo no tiene todos los asientos vendidos")

// RevisarCambioDeBus deja cambiar la salida a un bus solo si tiene cada asiento ya vendido, porque
// esos pasajeros conservan el número de su boleto.
func RevisarCambioDeBus(asientosDelBus, vendidos []int) error {
	var faltan []int
	for _, asiento := range vendidos {
		if !slices.Contains(asientosDelBus, asiento) && !slices.Contains(faltan, asiento) {
			faltan = append(faltan, asiento)
		}
	}
	if len(faltan) > 0 {
		slices.Sort(faltan)
		return fmt.Errorf("%w: faltan %v", ErrFaltanAsientosVendidos, faltan)
	}
	return nil
}

// Bus es un bus con su mapa de asientos. Cada piso tiene un solo tipo de asiento.
type Bus struct {
	Placa       string
	Comodidades []string
	Pisos       []Piso
	Asientos    []Asiento
}

type Piso struct {
	Numero      int
	TipoAsiento string
}

// Asiento es un lugar del mapa: su número en el boleto y dónde está en su piso.
type Asiento struct {
	Numero  int
	Piso    int
	Fila    int
	Columna int
}
