package dominio

import (
	"errors"
	"time"
)

const (
	// EsperaParaConciliar deja que un cobro reciente termine por su cuenta: hasta entonces puede estar
	// todavía en manos de quien está pagando.
	EsperaParaConciliar = 2 * time.Minute
	// PlazoParaResolver es lo más que un pago puede seguir sin resolver antes de alertar al supervisor.
	PlazoParaResolver = 15 * time.Minute
)

var (
	ErrPagoNoExiste = errors.New("el pago no existe")
	// ErrPagoResuelto avisa que otro proceso ya llevó el pago a su estado final.
	ErrPagoResuelto = errors.New("el pago ya está resuelto")
)

// EstadoDeCargo es lo que la pasarela dice de un cobro. El valor cero es un cobro que la pasarela
// todavía no decide.
type EstadoDeCargo int

const (
	CargoAprobado EstadoDeCargo = iota + 1
	CargoRechazado
)

// Cargo es el cobro tal como lo tiene la pasarela.
type Cargo struct {
	ID     string
	Estado EstadoDeCargo
	Motivo string
}

// Resolucion es lo que corresponde hacer con un pago sin resolver.
type Resolucion int

const (
	Esperar Resolucion = iota + 1
	Vender
	Cancelar
)

// ResolverCon decide con lo que dice la pasarela, nunca con lo que dice un aviso. Si la pasarela no
// tiene el cobro, nunca se cobró: la compra se cancela.
func ResolverCon(cargo Cargo, existe bool) Resolucion {
	switch {
	case !existe, cargo.Estado == CargoRechazado:
		return Cancelar
	case cargo.Estado == CargoAprobado:
		return Vender
	default:
		return Esperar
	}
}

// SinResolver dice si el pago todavía no llegó a su estado final.
func (p Pago) SinResolver() bool {
	return p.Estado == EnCurso || p.Estado == EnRevision
}
