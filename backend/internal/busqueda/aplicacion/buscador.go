// Package aplicacion tiene los casos de uso de la búsqueda de viajes.
package aplicacion

import (
	"context"
	"fmt"
	"time"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

// Viajes lee lo que se ofrece en la búsqueda. Viajes devuelve los que pasan por el origen dentro
// de [desde, hasta), ordenados por esa hora.
type Viajes interface {
	Ciudades(ctx context.Context) ([]string, error)
	Viajes(ctx context.Context, origen, destino string, desde, hasta time.Time) ([]dominio.Viaje, error)
}

type Buscador struct {
	viajes Viajes
	ahora  func() time.Time
}

func NuevoBuscador(viajes Viajes, ahora func() time.Time) *Buscador {
	return &Buscador{viajes: viajes, ahora: ahora}
}

// Buscar pide el día completo y después quita lo que ya no se puede comprar. Así lo que se pide
// no depende de la hora y la misma lectura sirve a todos los que buscan ese día.
func (b *Buscador) Buscar(ctx context.Context, origen, destino, fecha string) ([]dominio.Viaje, error) {
	ahora := b.ahora()
	busqueda, err := dominio.NuevaBusqueda(origen, destino, fecha, ahora)
	if err != nil {
		return nil, err
	}
	desde, hasta := busqueda.Dia()
	viajes, err := b.viajes.Viajes(ctx, busqueda.Origen, busqueda.Destino, desde, hasta)
	if err != nil {
		return nil, fmt.Errorf("buscar viajes de %s a %s el %s: %w", busqueda.Origen, busqueda.Destino, fecha, err)
	}
	var vigentes []dominio.Viaje
	for _, v := range viajes {
		if v.SePuedeComprar(ahora) {
			vigentes = append(vigentes, v)
		}
	}
	return vigentes, nil
}

func (b *Buscador) Ciudades(ctx context.Context) ([]string, error) {
	ciudades, err := b.viajes.Ciudades(ctx)
	if err != nil {
		return nil, fmt.Errorf("leer las ciudades: %w", err)
	}
	return ciudades, nil
}
