package aplicacion

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// sinCobro es el motivo de un pago que la pasarela no registró: nunca se cobró.
const sinCobro = "La pasarela no registró el cobro"

type PagosSinResolver interface {
	// Pago falla con dominio.ErrPagoNoExiste si no hay un pago con ese ID.
	Pago(ctx context.Context, pagoID string) (dominio.Pago, error)
	// SinResolver devuelve los pagos en curso o en revisión que empezaron hasta ese momento.
	SinResolver(ctx context.Context, hasta time.Time) ([]dominio.Pago, error)
	// Confirmar vende como en un pago normal. Falla con dominio.ErrAsientoPerdido si algún asiento ya
	// es de otra persona, y con dominio.ErrPagoResuelto si otro proceso ya lo resolvió.
	Confirmar(ctx context.Context, pago dominio.Pago, cargoID string, ahora time.Time) (dominio.Pago, error)
	// Cancelar deja el pago rechazado o devuelto y libera los asientos de su compra, en una sola
	// operación. Falla con dominio.ErrPagoResuelto si otro proceso ya lo resolvió.
	Cancelar(ctx context.Context, pago dominio.Pago, estado dominio.EstadoDePago, motivo, cargoID string) error
}

// ConsultaDeCobros es lo que la conciliación le pide a la pasarela.
type ConsultaDeCobros interface {
	// Consultar busca el cobro hecho con la llave del pago. existe es falso si la pasarela no tiene
	// ninguno.
	Consultar(ctx context.Context, llave string) (cargo dominio.Cargo, existe bool, err error)
	// Devolver no falla si el cargo ya estaba devuelto, así un reintento no cobra ni devuelve dos
	// veces.
	Devolver(ctx context.Context, cargoID string) error
}

// Devoluciones son las anulaciones cuyo dinero no se pudo devolver al anular.
type Devoluciones interface {
	// DevolucionesPendientes devuelve de la anulación más vieja a la más nueva las ventas anuladas
	// cuyo cobro con tarjeta sigue sin devolver.
	DevolucionesPendientes(ctx context.Context) ([]dominio.CobroPorDevolver, error)
	// Devuelta anota que el dinero ya volvió al pasajero.
	Devuelta(ctx context.Context, ventaID string) error
}

type Conciliacion struct {
	pagos        PagosSinResolver
	devoluciones Devoluciones
	pasarela     ConsultaDeCobros
	ahora        func() time.Time
}

func NuevaConciliacion(pagos PagosSinResolver, devoluciones Devoluciones, pasarela ConsultaDeCobros, ahora func() time.Time) *Conciliacion {
	return &Conciliacion{pagos: pagos, devoluciones: devoluciones, pasarela: pasarela, ahora: ahora}
}

// Resolver atiende el aviso de un pago. El aviso solo dice qué pago mirar: lo que se hace sale de
// consultar el cobro a la pasarela, así un aviso falso, repetido o desordenado no cambia nada. Un
// error vuelve para que el aviso se repita.
func (c *Conciliacion) Resolver(ctx context.Context, pagoID string) error {
	pago, err := c.pagos.Pago(ctx, pagoID)
	if errors.Is(err, dominio.ErrPagoNoExiste) {
		slog.WarnContext(ctx, "aviso de un pago que no existe", "pagoID", pagoID)
		return nil
	}
	if err != nil {
		return fmt.Errorf("leer el pago %s: %w", pagoID, err)
	}
	if !pago.SinResolver() {
		return nil
	}
	return c.resolver(ctx, pago)
}

// Conciliar resuelve los pagos que siguen sin resolver después de la espera y vuelve a pedir las
// devoluciones que fallaron al anular. Devuelve cuántos pagos siguen sin resolver pasado el plazo,
// para alertar al supervisor. Un pago o una devolución que falla no detiene a los demás.
func (c *Conciliacion) Conciliar(ctx context.Context) (atrasados int, err error) {
	ahora := c.ahora()
	pagos, err := c.pagos.SinResolver(ctx, ahora.Add(-dominio.EsperaParaConciliar))
	if err != nil {
		return 0, fmt.Errorf("leer los pagos sin resolver: %w", err)
	}
	var fallos []error
	for _, pago := range pagos {
		if err := c.resolver(ctx, pago); err != nil {
			fallos = append(fallos, err)
		}
	}
	sinResolver, err := c.pagos.SinResolver(ctx, ahora.Add(-dominio.PlazoParaResolver))
	if err != nil {
		fallos = append(fallos, fmt.Errorf("contar los pagos atrasados: %w", err))
	}
	fallos = append(fallos, c.devolverPendientes(ctx))
	return len(sinResolver), errors.Join(fallos...)
}

// devolverPendientes pide otra vez cada devolución que la pasarela no confirmó al anular. Si la
// pasarela ya la había hecho, pedirla de nuevo no devuelve dos veces: el cargo ya está devuelto.
func (c *Conciliacion) devolverPendientes(ctx context.Context) error {
	pendientes, err := c.devoluciones.DevolucionesPendientes(ctx)
	if err != nil {
		return fmt.Errorf("leer las devoluciones pendientes: %w", err)
	}
	var fallos []error
	for _, cobro := range pendientes {
		if err := c.devolver(ctx, cobro); err != nil {
			fallos = append(fallos, err)
		}
	}
	return errors.Join(fallos...)
}

func (c *Conciliacion) devolver(ctx context.Context, cobro dominio.CobroPorDevolver) error {
	conPlazo, cancelar := context.WithTimeout(ctx, dominio.PlazoDeCobro)
	defer cancelar()
	if err := c.pasarela.Devolver(conPlazo, cobro.CargoID); err != nil {
		slog.ErrorContext(ctx, devolucionPendiente, "ventaID", cobro.VentaID, "error", err)
		return fmt.Errorf("devolver el cobro de la venta anulada %s: %w", cobro.VentaID, err)
	}
	if err := c.devoluciones.Devuelta(ctx, cobro.VentaID); err != nil {
		return fmt.Errorf("anotar la devolución de la venta %s: %w", cobro.VentaID, err)
	}
	return nil
}

func (c *Conciliacion) resolver(ctx context.Context, pago dominio.Pago) error {
	cargo, existe, err := c.pasarela.Consultar(ctx, pago.ID)
	if err != nil {
		return fmt.Errorf("consultar el cobro del pago %s: %w", pago.ID, err)
	}
	switch dominio.ResolverCon(cargo, existe) {
	case dominio.Vender:
		err = c.vender(ctx, pago, cargo.ID)
	case dominio.Cancelar:
		motivo := cargo.Motivo
		if !existe {
			motivo = sinCobro
		}
		err = c.pagos.Cancelar(ctx, pago, dominio.Rechazado, motivo, cargo.ID)
	case dominio.Esperar:
		slog.InfoContext(ctx, "la pasarela todavía no decide el cobro", "pagoID", pago.ID)
	}
	if errors.Is(err, dominio.ErrPagoResuelto) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("resolver el pago %s: %w", pago.ID, err)
	}
	return nil
}

// vender confirma la venta. Si los asientos ya son de otra persona, devuelve el dinero y recién
// entonces cancela; si la devolución falla, el pago sigue sin resolver y se vuelve a intentar.
func (c *Conciliacion) vender(ctx context.Context, pago dominio.Pago, cargoID string) error {
	_, err := c.pagos.Confirmar(ctx, pago, cargoID, c.ahora())
	if !errors.Is(err, dominio.ErrAsientoPerdido) {
		return err
	}
	if err := c.pasarela.Devolver(ctx, cargoID); err != nil {
		return fmt.Errorf("devolver el cobro %s: %w", cargoID, err)
	}
	return c.pagos.Cancelar(ctx, pago, dominio.Devuelto, "Los asientos ya no estaban apartados", cargoID)
}
