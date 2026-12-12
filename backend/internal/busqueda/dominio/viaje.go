package dominio

import (
	"slices"
	"time"
)

// cierreDeVenta es cuánto antes de pasar por la parada del pasajero deja de ofrecerse el viaje.
const cierreDeVenta = 30 * time.Minute

// Parada es una parada de la ruta: su orden, desde 1, y la hora en que el bus pasa por ella.
type Parada struct {
	Orden    int
	Ciudad   string
	Terminal string
	Hora     time.Time
}

// Servicio es un tipo de asiento del bus con el precio del tramo del pasajero.
type Servicio struct {
	TipoAsiento    string
	PrecioCentimos int64
}

// Viaje es una salida vista desde el tramo del pasajero: dónde sube, dónde baja, cuánto cuesta ese
// tramo y cuántos asientos quedan libres en él. Siempre tiene al menos un servicio.
type Viaje struct {
	SalidaID       int64
	Sube           Parada
	Baja           Parada
	Servicios      []Servicio
	AsientosLibres int
}

// SeVende dice si todavía faltan más de 30 minutos para que el bus pase por donde sube el pasajero.
func SeVende(pasaPorElOrigen, ahora time.Time) bool {
	return pasaPorElOrigen.Sub(ahora) > cierreDeVenta
}

func (v Viaje) SePuedeComprar(ahora time.Time) bool {
	return sePuedeComprar(v.Sube, ahora)
}

func sePuedeComprar(sube Parada, ahora time.Time) bool {
	return SeVende(sube.Hora, ahora)
}

func (v Viaje) Duracion() time.Duration {
	return v.Baja.Hora.Sub(v.Sube.Hora)
}

func (v Viaje) PrecioDesde() int64 {
	precios := make([]int64, len(v.Servicios))
	for i, s := range v.Servicios {
		precios[i] = s.PrecioCentimos
	}
	return slices.Min(precios)
}
