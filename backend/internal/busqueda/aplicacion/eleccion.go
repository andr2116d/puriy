package aplicacion

import (
	"context"
	"fmt"
	"time"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

// Detalles lee los servicios de una salida en un tramo. No pasa por la caché: el precio que se ve al
// elegir es siempre el vigente.
type Detalles interface {
	Detalle(ctx context.Context, salidaID int64, sube, baja int) (dominio.DetalleViaje, error)
}

// Eleccion muestra los servicios de un viaje para que el pasajero compare y elija uno.
type Eleccion struct {
	detalles Detalles
	ahora    func() time.Time
}

func NuevaEleccion(detalles Detalles, ahora func() time.Time) *Eleccion {
	return &Eleccion{detalles: detalles, ahora: ahora}
}

// Servicios devuelve el viaje del tramo con sus servicios, o dominio.ErrVentaCerrada si ya faltan
// 30 minutos o menos para que el bus pase por donde sube el pasajero.
func (e *Eleccion) Servicios(ctx context.Context, salidaID int64, sube, baja int) (dominio.DetalleViaje, error) {
	detalle, err := e.detalles.Detalle(ctx, salidaID, sube, baja)
	if err != nil {
		return dominio.DetalleViaje{}, fmt.Errorf("leer los servicios de la salida %d: %w", salidaID, err)
	}
	if !detalle.SePuedeComprar(e.ahora()) {
		return dominio.DetalleViaje{}, fmt.Errorf("salida %d: %w", salidaID, dominio.ErrVentaCerrada)
	}
	return detalle, nil
}
