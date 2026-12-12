// Package dominio tiene lo que vale igual en todo Puriy por funcionar en el Perú.
package dominio

import "time"

// El Perú no cambia de hora en el año, así que basta un desfase fijo y la Lambda no necesita la base
// de zonas horarias.
var lima = time.FixedZone("America/Lima", -5*60*60)

// Lima es la hora en que el pasajero lee los horarios de su viaje.
func Lima() *time.Location {
	return lima
}
