package dominio

import (
	"time"

	programacion "github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

// Estado es cómo ve un asiento quien está comprando.
type Estado string

const (
	Libre   Estado = "libre"
	Vendido Estado = "vendido"
	Ocupado Estado = "apartado"
	Tuyo    Estado = "tuyo"
)

// EstadoDe recibe la compra que tiene apartado el asiento, vacía si ninguna, y la de quien mira.
func EstadoDe(vendido bool, apartadoPor, compraPropia string) Estado {
	switch {
	case vendido:
		return Vendido
	case apartadoPor == "":
		return Libre
	case apartadoPor == compraPropia:
		return Tuyo
	}
	return Ocupado
}

// AsientoDelMapa es un asiento del bus visto desde el tramo del pasajero.
type AsientoDelMapa struct {
	Numero         int
	Piso           int
	Fila           int
	Columna        int
	TipoAsiento    string
	Preferencial   bool
	PrecioCentimos int64
	Estado         Estado
}

// Mapa son los asientos de una salida para un tramo.
type Mapa struct {
	SalidaID int64
	Tramo    programacion.Tramo
	// PasaPorElOrigen es la hora en que el bus pasa por donde sube el pasajero.
	PasaPorElOrigen time.Time
	Asientos        []AsientoDelMapa
}
