package aplicacion

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Anulador interface {
	// Anular guarda la anulación, libera los asientos y deja VentaAnulada en el outbox en una sola
	// operación. Devuelve el cargo que hay que devolver, vacío si se pagó en efectivo. Falla con
	// dominio.ErrVentaAnulada si la venta ya estaba anulada.
	Anular(ctx context.Context, ventaID, motivo, hechoPor string, ahora time.Time) (cargoID string, err error)
	// Devuelta anota que el dinero ya volvió al pasajero.
	Devuelta(ctx context.Context, ventaID string) error
}

type Embarques interface {
	// Abordo dice si el pasajero de la venta ya embarcó.
	Abordo(ctx context.Context, ventaID string) (bool, error)
}

// SinEmbarques es el control provisional mientras el embarque (HU19) no registre quién subió al bus:
// nadie ha embarcado. HU19 lo reemplaza sin tocar el resto.
type SinEmbarques struct{}

func (SinEmbarques) Abordo(context.Context, string) (bool, error) { return false, nil }

type Anulaciones struct {
	anulador  Anulador
	embarques Embarques
	pasarela  Pasarela
	ahora     func() time.Time
}

func NuevasAnulaciones(anulador Anulador, embarques Embarques, pasarela Pasarela, ahora func() time.Time) *Anulaciones {
	return &Anulaciones{anulador: anulador, embarques: embarques, pasarela: pasarela, ahora: ahora}
}

// Anular anula la venta y devuelve el dinero. La anulación se guarda primero y la devolución a la
// pasarela después: una llamada externa no debe sostener una transacción abierta. Si la pasarela
// falla, la venta queda anulada con la devolución pendiente y la conciliación la reintenta.
func (a *Anulaciones) Anular(ctx context.Context, ventaID, motivo, hechoPor string) (dominio.EstadoDeDevolucion, error) {
	motivo = strings.TrimSpace(motivo)
	if motivo == "" {
		return "", dominio.ErrFaltaMotivo
	}
	abordo, err := a.embarques.Abordo(ctx, ventaID)
	if err != nil {
		return "", fmt.Errorf("saber si el pasajero embarcó: %w", err)
	}
	if abordo {
		return "", dominio.ErrYaEmbarco
	}
	cargo, err := a.anulador.Anular(ctx, ventaID, motivo, hechoPor, a.ahora())
	if err != nil {
		return "", err
	}
	if cargo == "" {
		return dominio.DevolucionEnCaja, nil
	}
	// Anulada la venta, la devolución se termina aunque quien la pidió cierre la página.
	ctx = context.WithoutCancel(ctx)
	conPlazo, cancelar := context.WithTimeout(ctx, dominio.PlazoDeCobro)
	defer cancelar()
	if err := a.pasarela.Devolver(conPlazo, cargo); err != nil {
		slog.ErrorContext(ctx, "devolución pendiente", "ventaID", ventaID, "error", err)
		return dominio.DevolucionPendiente, nil
	}
	if err := a.anulador.Devuelta(ctx, ventaID); err != nil {
		return "", fmt.Errorf("anotar la devolución: %w", err)
	}
	return dominio.DevolucionHecha, nil
}
