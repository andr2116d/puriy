package dominio

import "errors"

// EstadoDeDevolucion es en qué quedó el dinero de una venta anulada.
type EstadoDeDevolucion string

const (
	DevolucionHecha     EstadoDeDevolucion = "devuelta"
	DevolucionPendiente EstadoDeDevolucion = "pendiente"
	DevolucionEnCaja    EstadoDeDevolucion = "en_caja"
)

var (
	ErrFaltaMotivo   = errors.New("falta el motivo de la anulación")
	ErrYaEmbarco     = errors.New("el pasajero ya embarcó")
	ErrVentaAnulada  = errors.New("la venta ya está anulada")
	ErrVentaNoExiste = errors.New("la venta no existe")
)

// CobroPorDevolver es una venta anulada cuyo cobro con tarjeta todavía no volvió al pasajero.
type CobroPorDevolver struct {
	VentaID string
	CargoID string
}
