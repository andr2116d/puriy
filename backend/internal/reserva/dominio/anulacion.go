package dominio

import (
	"errors"

	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
)

// EstadoDeDevolucion es en qué quedó el dinero de una venta anulada.
type EstadoDeDevolucion string

const (
	DevolucionHecha     EstadoDeDevolucion = "devuelta"
	DevolucionPendiente EstadoDeDevolucion = "pendiente"
	DevolucionEnCaja    EstadoDeDevolucion = "en_caja"
	// DevolucionEnTerminal es lo cobrado con el POS o el Yape de la terminal: no pasó por la pasarela,
	// así que se devuelve ahí mismo.
	DevolucionEnTerminal EstadoDeDevolucion = "en_terminal"
)

// MaximoMotivo deja que el motivo entre completo en una línea de la nota de crédito.
const MaximoMotivo = 80

var (
	ErrFaltaMotivo   = errors.New("falta el motivo de la anulación")
	ErrMotivoLargo   = errors.New("el motivo de la anulación es muy largo")
	ErrYaEmbarco     = errors.New("el pasajero ya embarcó")
	ErrVentaAnulada  = errors.New("la venta ya está anulada")
	ErrVentaNoExiste = errors.New("la venta no existe")
	// ErrSinEfectivo avisa que ninguna caja abierta de la terminal puede devolver el efectivo.
	ErrSinEfectivo = errors.New("ninguna caja abierta de la terminal tiene el efectivo por devolver")
)

// VentaAnulada es lo que hace falta para devolver el dinero de una venta que se acaba de anular.
type VentaAnulada struct {
	Titular string
	Medio   caja.Medio
	// CargoID es el cobro de la pasarela; lo cobrado en la terminal no tiene.
	CargoID string
}

// DevolucionDe dice en qué quedó el dinero según con qué se pagó. devuelto es si la pasarela ya lo
// confirmó, y solo importa para lo que cobró ella.
func DevolucionDe(medio caja.Medio, devuelto bool) EstadoDeDevolucion {
	switch {
	case medio == caja.Efectivo:
		return DevolucionEnCaja
	case medio != caja.EnLinea:
		return DevolucionEnTerminal
	case devuelto:
		return DevolucionHecha
	}
	return DevolucionPendiente
}

// CobroPorDevolver es una venta anulada cuyo cobro con tarjeta todavía no volvió al pasajero.
type CobroPorDevolver struct {
	VentaID string
	CargoID string
}
