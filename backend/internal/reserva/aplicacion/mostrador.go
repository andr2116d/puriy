package aplicacion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	correo "github.com/andr2116d/puriy/backend/internal/correo/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// Enlazada es la compra que espera el pago de quien llamó por teléfono. El contacto sigue cifrado.
type Enlazada struct {
	Origen        string
	Destino       string
	MontoCentimos int64
	VenceEn       time.Time
	Contacto      []byte
}

// VentasDeAgente guarda lo que vende un agente desde su caja. Las dos operaciones fallan con
// caja.ErrSinCaja si no tiene una abierta.
type VentasDeAgente interface {
	// VenderEnCaja cobra y vende en una sola operación. Falla con dominio.ErrMontoDistinto si el monto
	// no es el total. Repetirla devuelve la misma venta.
	VenderEnCaja(ctx context.Context, compraID, agenteID string, medio caja.Medio, montoCentimos int64, ahora time.Time) (dominio.Pago, error)
	// Enlazar pasa la compra a quien tenga el secreto y le da el plazo del enlace para pagarla.
	Enlazar(ctx context.Context, compraID, agenteID, secreto string, ahora time.Time) (Enlazada, error)
}

type Cartero interface {
	Mandar(ctx context.Context, correo correo.Correo) error
}

// EnlaceDePago es lo que el agente recibe para dárselo a su cliente.
type EnlaceDePago struct {
	Direccion     string
	MontoCentimos int64
	VenceEn       time.Time
	// CorreoEnviado es falso si el correo no salió: el agente copia el enlace y lo manda por otro lado.
	CorreoEnviado bool
}

// Mostrador vende en nombre de un agente: en la terminal, con el dinero en la mano, o por teléfono,
// con un enlace de pago.
type Mostrador struct {
	ventas       VentasDeAgente
	llaves       Descifrador
	cartero      Cartero
	origenWeb    string
	nuevoSecreto func() string
	ahora        func() time.Time
}

func NuevoMostrador(ventas VentasDeAgente, llaves Descifrador, cartero Cartero, origenWeb string, nuevoSecreto func() string, ahora func() time.Time) *Mostrador {
	return &Mostrador{ventas: ventas, llaves: llaves, cartero: cartero, origenWeb: origenWeb, nuevoSecreto: nuevoSecreto, ahora: ahora}
}

func (m *Mostrador) Vender(ctx context.Context, compraID, agenteID string, medio caja.Medio, montoCentimos int64) (dominio.Pago, error) {
	if !medio.EnCaja() {
		return dominio.Pago{}, caja.ErrMontoInvalido
	}
	pago, err := m.ventas.VenderEnCaja(ctx, compraID, agenteID, medio, montoCentimos, m.ahora())
	if errors.Is(err, dominio.ErrAsientoPerdido) {
		return dominio.Pago{}, dominio.ErrAsientoOcupado
	}
	return pago, err
}

func (m *Mostrador) Enlazar(ctx context.Context, compraID, agenteID string) (EnlaceDePago, error) {
	secreto := m.nuevoSecreto()
	enlazada, err := m.ventas.Enlazar(ctx, compraID, agenteID, secreto, m.ahora())
	if err != nil {
		return EnlaceDePago{}, err
	}
	enlace := EnlaceDePago{Direccion: caja.Direccion(m.origenWeb, compraID, secreto), MontoCentimos: enlazada.MontoCentimos, VenceEn: enlazada.VenceEn}
	// La compra ya espera el pago: un correo que no sale no deshace la venta.
	if err := m.mandar(context.WithoutCancel(ctx), enlazada, enlace.Direccion); err != nil {
		slog.ErrorContext(ctx, "no salió el correo del enlace de pago", "compraID", compraID, "error", err)
		return enlace, nil
	}
	enlace.CorreoEnviado = true
	return enlace, nil
}

func (m *Mostrador) mandar(ctx context.Context, enlazada Enlazada, direccion string) error {
	datos, err := m.llaves.Descifrar(ctx, enlazada.Contacto)
	if err != nil {
		return fmt.Errorf("descifrar el contacto: %w", err)
	}
	var contacto dominio.Contacto
	if err := json.Unmarshal(datos, &contacto); err != nil {
		return fmt.Errorf("leer el contacto: %w", err)
	}
	return m.cartero.Mandar(ctx, correo.DelEnlace(contacto.Correo, correo.Enlace{
		Origen: enlazada.Origen, Destino: enlazada.Destino, MontoCentimos: enlazada.MontoCentimos, VenceEn: enlazada.VenceEn, Direccion: direccion,
	}))
}
