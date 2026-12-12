package dominio

import (
	"errors"
	"time"
)

// EstadoDeViaje es lo que «Mis viajes» dice de un boleto. Un viaje con algún pasajero que ya subió
// figura embarcado, y uno anulado figura anulado aunque el dinero aún no haya vuelto. Está en
// revisión mientras no se sabe si el pago se cobró.
type EstadoDeViaje string

const (
	ViajePagado     EstadoDeViaje = "pagado"
	ViajeEnRevision EstadoDeViaje = "en_revision"
	ViajeEmbarcado  EstadoDeViaje = "embarcado"
	ViajeAnulado    EstadoDeViaje = "anulado"
)

// CualesViajes elige entre lo que viene y lo que ya pasó.
type CualesViajes string

const (
	ViajesProximos   CualesViajes = "proximos"
	ViajesAnteriores CualesViajes = "anteriores"
)

// AsientoDeViaje es un asiento con el piso donde está y cómo es. Piso es 0 si el bus de la salida ya
// no tiene ese asiento.
type AsientoDeViaje struct {
	Numero int
	Piso   int
	Tipo   string
}

// Viaje es una venta de la cuenta tal como la ve su dueño. No lleva datos personales de los pasajeros.
// Con el pago en revisión todavía no hay venta, así que el código va vacío.
type Viaje struct {
	Codigo        string
	Origen        string
	Destino       string
	SaleEn        time.Time
	Terminal      string
	Asientos      []AsientoDeViaje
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
