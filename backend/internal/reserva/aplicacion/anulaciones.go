package aplicacion

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// devolucionPendiente es lo que cuenta la alarma de devoluciones, tanto al anular como en cada
// reintento de la conciliación.
const devolucionPendiente = "devolución pendiente"

type Anulador interface {
	// Anular guarda la anulación, libera los asientos, saca el efectivo de una caja y deja VentaAnulada
	// en el outbox en una sola operación. Falla con dominio.ErrVentaAnulada si la venta ya estaba
	// anulada y con dominio.ErrSinEfectivo si ninguna caja puede devolver el efectivo.
	Anular(ctx context.Context, ventaID, motivo, hechoPor string, ahora time.Time) (dominio.VentaAnulada, error)
	// PorAnular falla con dominio.ErrVentaNoExiste si no hay una venta con ese código.
	PorAnular(ctx context.Context, codigo string) (dominio.VentaPorAnular, error)
	// Devuelta anota que el dinero ya volvió al pasajero.
	Devuelta(ctx context.Context, ventaID string) error
}

type Embarques interface {
	// Abordo dice si el pasajero de la venta ya embarcó.
	Abordo(ctx context.Context, ventaID string) (bool, error)
}

type Anulaciones struct {
	anulador  Anulador
	embarques Embarques
	pasarela  Pasarela
	resumen   ResumenGuardado
	ahora     func() time.Time
}

func NuevasAnulaciones(anulador Anulador, embarques Embarques, pasarela Pasarela, resumen ResumenGuardado, ahora func() time.Time) *Anulaciones {
	return &Anulaciones{anulador: anulador, embarques: embarques, pasarela: pasarela, resumen: resumen, ahora: ahora}
}

// Buscar encuentra la venta por el código de reserva, escrito en mayúsculas o en minúsculas.
func (a *Anulaciones) Buscar(ctx context.Context, codigo string) (dominio.VentaPorAnular, error) {
	codigo = dominio.NormalizarDocumento(codigo)
	if !dominio.CodigoValido(codigo) {
		return dominio.VentaPorAnular{}, dominio.ErrVentaNoExiste
	}
	return a.anulador.PorAnular(ctx, codigo)
}

// Anular anula la venta y devuelve el dinero. La anulación se guarda primero y la devolución a la
// pasarela después: una llamada externa no debe sostener una transacción abierta. Si la pasarela
// falla, la venta queda anulada con la devolución pendiente y la conciliación la reintenta.
func (a *Anulaciones) Anular(ctx context.Context, ventaID, motivo, hechoPor string) (dominio.EstadoDeDevolucion, error) {
	motivo = strings.Join(strings.Fields(motivo), " ")
	if motivo == "" {
		return "", dominio.ErrFaltaMotivo
	}
	if utf8.RuneCountInString(motivo) > dominio.MaximoMotivo {
		return "", dominio.ErrMotivoLargo
	}
	abordo, err := a.embarques.Abordo(ctx, ventaID)
	if err != nil {
		return "", fmt.Errorf("saber si el pasajero embarcó: %w", err)
	}
	if abordo {
		return "", dominio.ErrYaEmbarco
	}
	anulada, err := a.anulador.Anular(ctx, ventaID, motivo, hechoPor, a.ahora())
	if err != nil {
		return "", err
	}
	a.resumen.Olvidar(ctx, anulada.Titular)
	if anulada.Medio != caja.EnLinea {
		return dominio.DevolucionDe(anulada.Medio, false), nil
	}
	// Anulada la venta, la devolución se termina aunque quien la pidió cierre la página.
	ctx = context.WithoutCancel(ctx)
	conPlazo, cancelar := context.WithTimeout(ctx, dominio.PlazoDeCobro)
	defer cancelar()
	if err := a.pasarela.Devolver(conPlazo, anulada.CargoID); err != nil {
		slog.ErrorContext(ctx, devolucionPendiente, "ventaID", ventaID, "error", err)
		return dominio.DevolucionPendiente, nil
	}
	if err := a.anulador.Devuelta(ctx, ventaID); err != nil {
		return "", fmt.Errorf("anotar la devolución: %w", err)
	}
	return dominio.DevolucionHecha, nil
}
