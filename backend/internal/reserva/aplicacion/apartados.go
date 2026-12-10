// Package aplicacion tiene los casos de uso para apartar y soltar asientos.
package aplicacion

import (
	"context"
	"slices"
	"time"

	busqueda "github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
	programacion "github.com/andr2116d/puriy/backend/internal/programacion/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// Pedido es el asiento que alguien quiere apartar. Sin CompraID empieza una compra nueva.
type Pedido struct {
	SalidaID             int64
	Tramo                programacion.Tramo
	CompraID             string
	Titular              string
	Asiento              int
	NecesitaPreferencial bool
}

type Reservas interface {
	// Mapa falla con dominio.ErrViajeNoDisponible si la salida no existe, está cancelada o no tiene
	// ese tramo.
	Mapa(ctx context.Context, salidaID int64, tramo programacion.Tramo, compraID string, ahora time.Time) (dominio.Mapa, error)
	// Apartar guarda el asiento en una sola operación: si otra compra lo tiene o se vendió en un tramo
	// que se cruza, no cambia nada y falla con dominio.ErrAsientoOcupado.
	Apartar(ctx context.Context, pedido Pedido, asiento dominio.AsientoDelBus, ahora time.Time) (dominio.Compra, error)
	Soltar(ctx context.Context, compraID, titular string, asiento int) error
	Compra(ctx context.Context, compraID, titular string) (dominio.Compra, error)
}

type Apartados struct {
	reservas Reservas
	ahora    func() time.Time
}

func NuevosApartados(reservas Reservas, ahora func() time.Time) *Apartados {
	return &Apartados{reservas: reservas, ahora: ahora}
}

// Mapa devuelve los asientos de la salida para el tramo, vistos desde la compra de quien pregunta.
func (a *Apartados) Mapa(ctx context.Context, salidaID int64, tramo programacion.Tramo, compraID string) (dominio.Mapa, error) {
	ahora := a.ahora()
	mapa, err := a.reservas.Mapa(ctx, salidaID, tramo, compraID, ahora)
	if err != nil {
		return dominio.Mapa{}, err
	}
	if !busqueda.SeVende(mapa.PasaPorElOrigen, ahora) {
		return dominio.Mapa{}, dominio.ErrViajeNoDisponible
	}
	return mapa, nil
}

func (a *Apartados) Apartar(ctx context.Context, pedido Pedido) (dominio.Compra, error) {
	mapa, err := a.Mapa(ctx, pedido.SalidaID, pedido.Tramo, pedido.CompraID)
	if err != nil {
		return dominio.Compra{}, err
	}
	i := slices.IndexFunc(mapa.Asientos, func(asiento dominio.AsientoDelMapa) bool { return asiento.Numero == pedido.Asiento })
	if i < 0 {
		return dominio.Compra{}, dominio.ErrAsientoNoExiste
	}
	asiento := dominio.AsientoDelBus{Numero: pedido.Asiento, Preferencial: mapa.Asientos[i].Preferencial}
	return a.reservas.Apartar(ctx, pedido, asiento, a.ahora())
}

func (a *Apartados) Soltar(ctx context.Context, compraID, titular string, asiento int) error {
	return a.reservas.Soltar(ctx, compraID, titular, asiento)
}

func (a *Apartados) Compra(ctx context.Context, compraID, titular string) (dominio.Compra, error) {
	return a.reservas.Compra(ctx, compraID, titular)
}
