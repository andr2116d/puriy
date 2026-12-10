// Package aplicacion tiene los casos de uso de la búsqueda de viajes.
package aplicacion

import (
	"context"
	"fmt"
	"time"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

// Viajes lee lo que se ofrece en la búsqueda. Cada método devuelve los viajes que pasan por el
// origen dentro de [desde, hasta), ordenados por esa hora; ViajesDesde llega a cualquier ciudad y
// ViajesHacia sale de cualquier ciudad.
type Viajes interface {
	Ciudades(ctx context.Context) ([]string, error)
	Viajes(ctx context.Context, origen, destino string, desde, hasta time.Time) ([]dominio.Viaje, error)
	ViajesDesde(ctx context.Context, origen string, desde, hasta time.Time) ([]dominio.Viaje, error)
	ViajesHacia(ctx context.Context, destino string, desde, hasta time.Time) ([]dominio.Viaje, error)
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
func (b *Buscador) Buscar(ctx context.Context, origen, destino, fecha string) (dominio.Resultado, error) {
	ahora := b.ahora()
	busqueda, err := dominio.NuevaBusqueda(origen, destino, fecha, ahora)
	if err != nil {
		return dominio.Resultado{}, err
	}
	desde, hasta := busqueda.Dia()
	viajes, err := b.viajes.Viajes(ctx, busqueda.Origen, busqueda.Destino, desde, hasta)
	if err != nil {
		return dominio.Resultado{}, fmt.Errorf("buscar viajes de %s a %s el %s: %w", busqueda.Origen, busqueda.Destino, fecha, err)
	}
	if directos := vigentes(viajes, ahora); len(directos) > 0 {
		return dominio.Resultado{Viajes: directos}, nil
	}
	conexiones, err := b.conexiones(ctx, busqueda, ahora)
	if err != nil {
		return dominio.Resultado{}, err
	}
	return dominio.Resultado{Conexiones: conexiones}, nil
}

// El segundo bus se busca hasta el día siguiente porque quien sale de noche hace el cambio de
// madrugada.
func (b *Buscador) conexiones(ctx context.Context, busqueda dominio.Busqueda, ahora time.Time) ([]dominio.Conexion, error) {
	desde, hasta := busqueda.Dia()
	primeros, err := b.viajes.ViajesDesde(ctx, busqueda.Origen, desde, hasta)
	if err != nil {
		return nil, fmt.Errorf("buscar viajes desde %s: %w", busqueda.Origen, err)
	}
	segundos, err := b.viajes.ViajesHacia(ctx, busqueda.Destino, desde, hasta.AddDate(0, 0, 1))
	if err != nil {
		return nil, fmt.Errorf("buscar viajes hacia %s: %w", busqueda.Destino, err)
	}
	return dominio.Conexiones(vigentes(primeros, ahora), segundos), nil
}

func vigentes(viajes []dominio.Viaje, ahora time.Time) []dominio.Viaje {
	var quedan []dominio.Viaje
	for _, v := range viajes {
		if v.SePuedeComprar(ahora) {
			quedan = append(quedan, v)
		}
	}
	return quedan
}

func (b *Buscador) Ciudades(ctx context.Context) ([]string, error) {
	ciudades, err := b.viajes.Ciudades(ctx)
	if err != nil {
		return nil, fmt.Errorf("leer las ciudades: %w", err)
	}
	return ciudades, nil
}
