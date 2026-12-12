package dominio

import (
	"crypto/rand"
	"errors"
	"regexp"
	"time"

	programacion "github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

const (
	// PlazoDeCobro es cuánto se espera a la pasarela antes de dejar el pago en revisión.
	PlazoDeCobro = 10 * time.Second
	// TiempoParaCobrar es lo que la compra sigue vigente desde que empieza el cobro: el plazo de la
	// pasarela y un margen para guardar la venta.
	TiempoParaCobrar = PlazoDeCobro + 30*time.Second
)

// EstadoDePago es en qué quedó un cobro.
type EstadoDePago string

const (
	PorPagar   EstadoDePago = "pendiente"
	EnCurso    EstadoDePago = "en_curso"
	Aprobado   EstadoDePago = "aprobado"
	Rechazado  EstadoDePago = "rechazado"
	EnRevision EstadoDePago = "en_revision"
	Devuelto   EstadoDePago = "devuelto"
)

var (
	ErrPagoEnCurso    = errors.New("la compra ya tiene un cobro en marcha")
	ErrFaltanDatos    = errors.New("faltan los datos de los pasajeros")
	ErrAsientoPerdido = errors.New("el asiento ya es de otra persona")
	ErrPagoDevuelto   = errors.New("el cobro se devolvió")
	ErrMontoDistinto  = errors.New("el monto cobrado no es el total de la compra")
)

// PagoRechazado lleva el motivo con palabras que el pasajero entiende.
type PagoRechazado struct {
	Motivo string
}

func (p PagoRechazado) Error() string { return "pago rechazado: " + p.Motivo }

// AsientoCobrado es un asiento tal como se cobra. La huella y los datos del pasajero viajan cifrados
// hasta la venta.
type AsientoCobrado struct {
	Numero         int
	PrecioCentimos int64
	Huella         []byte
	Datos          []byte
}

// Pago es un cobro con la copia de lo que se cobra, que sigue ahí aunque los apartados venzan.
type Pago struct {
	ID       string
	CompraID string
	Titular  string
	SalidaID int64
	Tramo    programacion.Tramo
	Asientos []AsientoCobrado
	Contacto []byte
	// Las huellas del contacto pasan a la venta para encontrarla sin cuenta.
	HuellaCorreo    []byte
	HuellaDocumento []byte
	MontoCentimos   int64
	Estado          EstadoDePago
	Codigo          string
}

// Sin 0, O, 1 ni I, que se confunden al dictar el código.
const alfabetoDeCodigo = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// NuevoCodigo devuelve un código de reserva de 6 caracteres.
func NuevoCodigo() string {
	// El alfabeto tiene 32 caracteres, así cada byte cae en uno sin favorecer a ninguno.
	codigo := make([]byte, 6)
	_, _ = rand.Read(codigo)
	for i := range codigo {
		codigo[i] = alfabetoDeCodigo[int(codigo[i])%len(alfabetoDeCodigo)]
	}
	return string(codigo)
}

// Un número de tarjeta tiene de 13 a 19 dígitos, a veces separados por espacios o guiones.
var numeroDeTarjeta = regexp.MustCompile(`(?:[0-9][ -]?){12,18}[0-9]`)

// PareceTarjeta dice si el texto trae algo con forma de número de tarjeta, que nunca debe llegar a
// Puriy.
func PareceTarjeta(texto string) bool {
	return numeroDeTarjeta.MatchString(texto)
}
