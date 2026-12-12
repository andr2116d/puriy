package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

const canalWeb caja.Canal = "web"

// procedencia es por dónde entra una venta y, si la hizo un agente, de qué caja sale.
type procedencia struct {
	canal  caja.Canal
	cajaID *string
}

// procedenciaDe sale del enlace que el agente mandó, así la venta es suya la confirme la API o la
// conciliación. Sin enlace, la compra es de la web.
func procedenciaDe(ctx context.Context, tx pgx.Tx, compraID string) (procedencia, error) {
	var cajaID string
	err := tx.QueryRow(ctx, "SELECT caja_id FROM enlaces_de_pago WHERE compra_id::text = $1", compraID).Scan(&cajaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return procedencia{canal: canalWeb}, nil
	}
	return procedencia{canal: caja.Telefono, cajaID: &cajaID}, err
}

// cajaAbierta comparte la fila de la caja hasta terminar la venta: el agente vende varias a la vez,
// pero la caja no se cierra en medio de una.
func cajaAbierta(ctx context.Context, tx pgx.Tx, agenteID string) (string, error) {
	var cajaID string
	err := tx.QueryRow(ctx, "SELECT id FROM cajas WHERE agente = $1 AND cerrada_en IS NULL FOR SHARE", agenteID).Scan(&cajaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", caja.ErrSinCaja
	}
	return cajaID, err
}

// VenderEnCaja anota el pago y vende en la misma transacción. El dinero ya está en manos del agente,
// así que no hay nada que esperar ni un pago a medias que conciliar.
func (r *Repositorio) VenderEnCaja(ctx context.Context, compraID, agenteID string, medio caja.Medio, montoCentimos int64, ahora time.Time) (dominio.Pago, error) {
	var (
		pago     dominio.Pago
		repetido bool
	)
	codigo, err := r.conCodigo(ctx, func(tx pgx.Tx, codigo string) error {
		if err := bloquear(ctx, tx, "pago:"+compraID); err != nil {
			return err
		}
		titular := dominio.TitularDeMostrador(agenteID)
		anterior, hay, err := ultimoPago(ctx, tx, compraID, titular)
		if err != nil {
			return err
		}
		if hay {
			pago, repetido = anterior, true
			return nil
		}
		cajaID, err := cajaAbierta(ctx, tx, agenteID)
		if err != nil {
			return err
		}
		if err := sinPagoEnMarcha(ctx, tx, compraID); err != nil {
			return err
		}
		if pago, err = prepararCobro(ctx, tx, compraID, dominio.TitularDeCuenta(agenteID), ahora); err != nil {
			return err
		}
		if pago.MontoCentimos != montoCentimos {
			return dominio.ErrMontoDistinto
		}
		pago.Titular = titular
		if err := anotarCobro(ctx, tx, &pago, medio, ahora); err != nil {
			return err
		}
		return vender(ctx, tx, pago, procedencia{canal: caja.Terminal, cajaID: &cajaID}, "", codigo, ahora)
	})
	if err != nil {
		return dominio.Pago{}, fmt.Errorf("vender en la caja: %w", err)
	}
	if !repetido {
		pago.Estado, pago.Codigo = dominio.Aprobado, codigo
	}
	return pago, nil
}

// Enlazar deja la compra a nombre de quien tenga el secreto, por eso el agente ya no puede cambiarla
// y tampoco cuenta contra las que él tiene en curso.
func (r *Repositorio) Enlazar(ctx context.Context, compraID, agenteID, secreto string, ahora time.Time) (aplicacion.Enlazada, error) {
	var enlazada aplicacion.Enlazada
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := bloquear(ctx, tx, "pago:"+compraID); err != nil {
			return err
		}
		cajaID, err := cajaAbierta(ctx, tx, agenteID)
		if err != nil {
			return err
		}
		if err := sinPagoEnMarcha(ctx, tx, compraID); err != nil {
			return err
		}
		pago, err := prepararCobro(ctx, tx, compraID, dominio.TitularDeCuenta(agenteID), ahora)
		if err != nil {
			return err
		}
		enlazada = aplicacion.Enlazada{MontoCentimos: pago.MontoCentimos, VenceEn: ahora.Add(caja.VigenciaDelEnlace), Contacto: pago.Contacto}
		_, err = tx.Exec(ctx, "UPDATE compras SET titular = $2, vence_en = $3 WHERE id::text = $1", compraID, dominio.TitularDeNavegador(secreto), enlazada.VenceEn)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO enlaces_de_pago (compra_id, caja_id, monto_centimos, vence_en, creado_en) VALUES ($1, $2, $3, $4, $5)",
			compraID, cajaID, enlazada.MontoCentimos, enlazada.VenceEn, ahora)
		if err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT o.ciudad, d.ciudad FROM salidas s
			JOIN paradas po ON po.ruta_id = s.ruta_id AND po.orden = $2 JOIN terminales o ON o.id = po.terminal_id
			JOIN paradas pd ON pd.ruta_id = s.ruta_id AND pd.orden = $3 JOIN terminales d ON d.id = pd.terminal_id
			WHERE s.id = $1`, pago.SalidaID, pago.Tramo.Origen, pago.Tramo.Destino).Scan(&enlazada.Origen, &enlazada.Destino)
	})
	if err != nil {
		return aplicacion.Enlazada{}, fmt.Errorf("crear el enlace de pago: %w", err)
	}
	return enlazada, nil
}
