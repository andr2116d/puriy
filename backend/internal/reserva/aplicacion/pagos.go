package aplicacion

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// Cobro es lo que se le pide a la pasarela. Llave identifica el cobro, así repetirlo no cobra dos
// veces.
type Cobro struct {
	Token         string
	MontoCentimos int64
	Llave         string
}

type Pasarela interface {
	// Cobrar devuelve el identificador del cargo o dominio.PagoRechazado. Cualquier otro error deja
	// sin saber si se cobró.
	Cobrar(ctx context.Context, cobro Cobro) (string, error)
	Devolver(ctx context.Context, cargoID string) error
}

type Cobros interface {
	// Resumen devuelve el último pago de la compra o, sin ninguno, lo que se va a cobrar.
	Resumen(ctx context.Context, compraID, titular string, ahora time.Time) (dominio.Pago, error)
	// Iniciar anota el cobro antes de pedirlo. nuevo es falso si la compra ya tiene uno aprobado, en
	// revisión o en marcha, que es el que devuelve.
	Iniciar(ctx context.Context, compraID, titular string, ahora time.Time) (pago dominio.Pago, nuevo bool, err error)
	Rechazar(ctx context.Context, pago dominio.Pago, motivo string) error
	// Revisar deja el pago en revisión y los asientos apartados hasta que se resuelva.
	Revisar(ctx context.Context, pago dominio.Pago, cargoID string, ahora time.Time) error
	// Confirmar vende los asientos, guarda la venta y el evento en una sola operación. Falla con
	// dominio.ErrAsientoPerdido si alguno ya es de otra persona.
	Confirmar(ctx context.Context, pago dominio.Pago, cargoID string, ahora time.Time) (dominio.Pago, error)
	Devolver(ctx context.Context, pago dominio.Pago, cargoID string) error
}

// ResumenGuardado es el resumen del panel que una compra nueva deja viejo.
type ResumenGuardado interface {
	Olvidar(ctx context.Context, titular string)
}

type Pagos struct {
	cobros   Cobros
	pasarela Pasarela
	resumen  ResumenGuardado
	ahora    func() time.Time
}

func NuevosPagos(cobros Cobros, pasarela Pasarela, resumen ResumenGuardado, ahora func() time.Time) *Pagos {
	return &Pagos{cobros: cobros, pasarela: pasarela, resumen: resumen, ahora: ahora}
}

func (p *Pagos) Resumen(ctx context.Context, compraID, titular string) (dominio.Pago, error) {
	return p.cobros.Resumen(ctx, compraID, titular, p.ahora())
}

// Pagar cobra una sola vez la compra y confirma la venta. Si no se sabe qué pasó con el dinero, el
// pago queda en revisión: ni se confirma ni se rechaza por suposición.
func (p *Pagos) Pagar(ctx context.Context, compraID, titular, token string) (dominio.Pago, error) {
	pago, nuevo, err := p.cobros.Iniciar(ctx, compraID, titular, p.ahora())
	if err != nil {
		return dominio.Pago{}, err
	}
	if !nuevo {
		if pago.Estado == dominio.EnCurso {
			return dominio.Pago{}, dominio.ErrPagoEnCurso
		}
		return pago, nil
	}
	// Una vez anotado, el cobro se termina aunque el pasajero cierre la página.
	ctx = context.WithoutCancel(ctx)
	conPlazo, cancelar := context.WithTimeout(ctx, dominio.PlazoDeCobro)
	defer cancelar()
	cargo, err := p.pasarela.Cobrar(conPlazo, Cobro{Token: token, MontoCentimos: pago.MontoCentimos, Llave: pago.ID})
	var rechazo dominio.PagoRechazado
	switch {
	case errors.As(err, &rechazo):
		if err := p.cobros.Rechazar(ctx, pago, rechazo.Motivo); err != nil {
			return dominio.Pago{}, fmt.Errorf("anotar el rechazo: %w", err)
		}
		return dominio.Pago{}, rechazo
	case err != nil:
		return p.enRevision(ctx, pago, "", err)
	}
	vendido, err := p.cobros.Confirmar(ctx, pago, cargo, p.ahora())
	if errors.Is(err, dominio.ErrAsientoPerdido) {
		return p.devolver(ctx, pago, cargo)
	}
	if err != nil {
		return p.enRevision(ctx, pago, cargo, err)
	}
	p.resumen.Olvidar(ctx, pago.Titular)
	return vendido, nil
}

func (p *Pagos) devolver(ctx context.Context, pago dominio.Pago, cargo string) (dominio.Pago, error) {
	if err := p.pasarela.Devolver(ctx, cargo); err != nil {
		return p.enRevision(ctx, pago, cargo, err)
	}
	if err := p.cobros.Devolver(ctx, pago, cargo); err != nil {
		return dominio.Pago{}, fmt.Errorf("anotar la devolución: %w", err)
	}
	return dominio.Pago{}, dominio.ErrPagoDevuelto
}

func (p *Pagos) enRevision(ctx context.Context, pago dominio.Pago, cargo string, causa error) (dominio.Pago, error) {
	slog.ErrorContext(ctx, "pago en revisión", "pagoID", pago.ID, "error", causa)
	if err := p.cobros.Revisar(ctx, pago, cargo, p.ahora()); err != nil {
		return dominio.Pago{}, fmt.Errorf("dejar el pago en revisión: %w", err)
	}
	p.resumen.Olvidar(ctx, pago.Titular)
	pago.Estado = dominio.EnRevision
	return pago, nil
}
