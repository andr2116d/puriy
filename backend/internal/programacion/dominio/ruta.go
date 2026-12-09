package dominio

import (
	"errors"
	"fmt"
	"time"
)

var ErrRutaInvalida = errors.New("ruta inválida")

// Parada es una terminal de la ruta y los minutos que se tarda en llegar desde la anterior; la
// primera no tiene anterior.
type Parada struct {
	Terminal             string
	MinutosDesdeAnterior int
}

type Ruta struct {
	Nombre  string
	Paradas []Parada
}

func NuevaRuta(nombre string, paradas []Parada) (Ruta, error) {
	if nombre == "" {
		return Ruta{}, fmt.Errorf("%w: falta el nombre", ErrRutaInvalida)
	}
	if len(paradas) < 2 {
		return Ruta{}, fmt.Errorf("%w: %s necesita al menos dos paradas", ErrRutaInvalida, nombre)
	}
	vistas := make(map[string]bool, len(paradas))
	for i, p := range paradas {
		switch {
		case p.Terminal == "":
			return Ruta{}, fmt.Errorf("%w: la parada %d de %s no tiene terminal", ErrRutaInvalida, i+1, nombre)
		case vistas[p.Terminal]:
			return Ruta{}, fmt.Errorf("%w: %s pasa dos veces por %s", ErrRutaInvalida, nombre, p.Terminal)
		case i == 0 && p.MinutosDesdeAnterior != 0:
			return Ruta{}, fmt.Errorf("%w: la primera parada de %s no tiene anterior", ErrRutaInvalida, nombre)
		case i > 0 && p.MinutosDesdeAnterior <= 0:
			return Ruta{}, fmt.Errorf("%w: la parada %d de %s necesita los minutos desde la anterior", ErrRutaInvalida, i+1, nombre)
		}
		vistas[p.Terminal] = true
	}
	return Ruta{Nombre: nombre, Paradas: paradas}, nil
}

// Duracion es lo que tarda el bus de la primera a la última parada.
func (r Ruta) Duracion() time.Duration {
	var minutos int
	for _, p := range r.Paradas {
		minutos += p.MinutosDesdeAnterior
	}
	return time.Duration(minutos) * time.Minute
}

func (r Ruta) TieneTramo(t Tramo) bool {
	return t.Origen >= 1 && t.Destino > t.Origen && t.Destino <= len(r.Paradas)
}
