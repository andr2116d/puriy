// Package dominio tiene las reglas de la caja de un turno: lo que se vende en ella y cómo se cierra.
package dominio

import (
	"errors"
	"slices"
	"time"
)

// Medio es con qué se paga una venta.
type Medio string

const (
	Efectivo Medio = "efectivo"
	Tarjeta  Medio = "tarjeta"
	Yape     Medio = "yape"
	// EnLinea es lo que cobra la pasarela, sin pasar por las manos del agente.
	EnLinea Medio = "en_linea"
)

// Canal es por dónde se vendió.
type Canal string

const (
	Terminal Canal = "terminal"
	Telefono Canal = "telefono"
)

// MaximoDeCaja deja pasar cualquier turno real y frena un monto escrito con ceros de más.
const MaximoDeCaja = 100_000_00

var (
	ErrCajaAbierta      = errors.New("el agente ya tiene una caja abierta")
	ErrSinCaja          = errors.New("el agente no tiene una caja abierta")
	ErrTerminalNoExiste = errors.New("la terminal no existe")
	ErrMontoInvalido    = errors.New("el monto no es válido")
)

// MediosDeCaja son los que el agente recibe en la terminal y cuenta al cerrar.
func MediosDeCaja() []Medio { return []Medio{Efectivo, Tarjeta, Yape} }

// EnCaja dice si el medio lo recibe el agente en la terminal.
func (m Medio) EnCaja() bool { return slices.Contains(MediosDeCaja(), m) }

// MontoValido dice si el monto puede ser el de una caja: cero o más, y sin ceros de más.
func MontoValido(centimos int64) bool { return centimos >= 0 && centimos <= MaximoDeCaja }

// Lugar es la terminal donde se abre una caja.
type Lugar struct {
	ID     int64
	Nombre string
	Ciudad string
}

// Venta es una venta hecha desde la caja.
type Venta struct {
	Codigo        string
	Canal         Canal
	Medio         Medio
	MontoCentimos int64
	HechaEn       time.Time
	Anulada       bool
}

// Devolucion es el efectivo que salió de la caja por una venta anulada de otro turno.
type Devolucion struct {
	Codigo        string
	MontoCentimos int64
	HechaEn       time.Time
}

// Caja es el turno de un agente en una terminal. Todo lo que vende sale de ella.
type Caja struct {
	ID              string
	Agente          string
	Lugar           Lugar
	InicialCentimos int64
	AbiertaEn       time.Time
	Ventas          []Venta
	Enlaces         []Enlace
	Devoluciones    []Devolucion
}

// Vendido suma lo que se vendió con ese medio. Una venta anulada no cuenta, porque su dinero se
// devuelve.
func (c Caja) Vendido(medio Medio) int64 {
	var total int64
	for _, v := range c.Ventas {
		if v.Medio == medio && !v.Anulada {
			total += v.MontoCentimos
		}
	}
	return total
}

// Devuelto suma el efectivo de las ventas anuladas de otros turnos. Las de este turno no van aquí,
// porque ya no cuentan como vendidas.
func (c Caja) Devuelto() int64 {
	var total int64
	for _, d := range c.Devoluciones {
		total += d.MontoCentimos
	}
	return total
}

// Cuenta es lo vendido, lo esperado y lo contado con un medio de pago.
type Cuenta struct {
	Medio            Medio
	VendidoCentimos  int64
	DevueltoCentimos int64
	EsperadoCentimos int64
	ContadoCentimos  int64
}

// Diferencia es positiva si sobra dinero y negativa si falta.
func (c Cuenta) Diferencia() int64 { return c.ContadoCentimos - c.EsperadoCentimos }

// Cierre es cómo queda una caja al terminar el turno.
type Cierre struct {
	Caja      Caja
	CerradaEn time.Time
	Cuentas   []Cuenta
}

// Diferencia junta la de todos los medios.
func (c Cierre) Diferencia() int64 {
	var total int64
	for _, cuenta := range c.Cuentas {
		total += cuenta.Diferencia()
	}
	return total
}

// Cerrar compara lo vendido con lo contado en cada medio. El efectivo esperado incluye el monto con
// que empezó la caja y descuenta lo que devolvió de otros turnos. Un medio que no viene en contado vale cero, así nunca se esconde un faltante.
func (c Caja) Cerrar(contado map[Medio]int64, ahora time.Time) (Cierre, error) {
	for medio, monto := range contado {
		if !medio.EnCaja() || !MontoValido(monto) {
			return Cierre{}, ErrMontoInvalido
		}
	}
	cierre := Cierre{Caja: c, CerradaEn: ahora}
	for _, medio := range MediosDeCaja() {
		cuenta := Cuenta{Medio: medio, VendidoCentimos: c.Vendido(medio), ContadoCentimos: contado[medio]}
		cuenta.EsperadoCentimos = cuenta.VendidoCentimos
		if medio == Efectivo {
			cuenta.DevueltoCentimos = c.Devuelto()
			cuenta.EsperadoCentimos += c.InicialCentimos - cuenta.DevueltoCentimos
		}
		cierre.Cuentas = append(cierre.Cuentas, cuenta)
	}
	return cierre, nil
}
