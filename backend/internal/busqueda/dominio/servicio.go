package dominio

import (
	"errors"
	"time"
)

var (
	ErrViajeNoEncontrado = errors.New("el viaje no existe o no va de esa parada a esa otra")
	ErrVentaCerrada      = errors.New("el viaje ya no está a la venta")
)

// ServicioDelViaje es un tipo de asiento del bus visto desde el tramo del pasajero: en qué pisos
// está, cuánto cuesta ese tramo y cuántos asientos de ese tipo quedan libres en él.
type ServicioDelViaje struct {
	TipoAsiento    string
	Pisos          []int
	PrecioCentimos int64
	AsientosLibres int
}

// Agotado dice si ya no queda ningún asiento de este tipo en el tramo; entonces no se puede elegir.
func (s ServicioDelViaje) Agotado() bool {
	return s.AsientosLibres <= 0
}

// DetalleViaje es una salida vista desde el tramo del pasajero, con las comodidades del bus y cada
// servicio que puede elegir. El precio se lee de la base al pedirlo, nunca de la caché.
type DetalleViaje struct {
	SalidaID    int64
	Sube        Parada
	Baja        Parada
	Comodidades []string
	Servicios   []ServicioDelViaje
}

func (d DetalleViaje) SePuedeComprar(ahora time.Time) bool {
	return sePuedeComprar(d.Sube, ahora)
}
