package dominio

import (
	"errors"
	"time"
)

// EstadoDeViaje es lo que «Mis viajes» dice de un boleto. Un viaje con algún pasajero que ya subió
// figura embarcado, y uno anulado figura anulado aunque el dinero aún no haya vuelto.
type EstadoDeViaje string

const (
	ViajePagado    EstadoDeViaje = "pagado"
	ViajeEmbarcado EstadoDeViaje = "embarcado"
	ViajeAnulado   EstadoDeViaje = "anulado"
)

// CualesViajes elige entre lo que viene y lo que ya pasó.
type CualesViajes string

const (
	ViajesProximos   CualesViajes = "proximos"
	ViajesAnteriores CualesViajes = "anteriores"
)

// Viaje es una venta de la cuenta tal como la ve su dueño. No lleva datos personales de los pasajeros.
type Viaje struct {
	Codigo        string
	Origen        string
	Destino       string
	SaleEn        time.Time
	Asientos      []int
	TotalCentimos int64
	Estado        EstadoDeViaje
	Documentos    Documentos
}

// ErrConsultaInvalida es una página o unos viajes que no existen: se rechazan sin ir a la base.
var ErrConsultaInvalida = errors.New("la consulta de viajes no es válida")

// PaginaDeViajes es una tanda de viajes y si quedan más por leer.
type PaginaDeViajes struct {
	Viajes []Viaje
	HayMas bool
}
