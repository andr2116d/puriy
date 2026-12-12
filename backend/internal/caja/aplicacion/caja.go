// Package aplicacion tiene los casos de uso de la caja: abrirla al empezar el turno, verla y cerrarla.
package aplicacion

import (
	"context"
	"time"

	"github.com/andr2116d/puriy/backend/internal/caja/dominio"
)

type Cajas interface {
	Lugares(ctx context.Context) ([]dominio.Lugar, error)
	// Abrir falla con dominio.ErrCajaAbierta si el agente ya tiene una, y con
	// dominio.ErrTerminalNoExiste si no hay una terminal con ese ID.
	Abrir(ctx context.Context, agente string, terminalID, inicialCentimos int64, ahora time.Time) error
	// Abierta falla con dominio.ErrSinCaja si el agente no tiene ninguna.
	Abierta(ctx context.Context, agente string) (dominio.Caja, error)
	// Cerrar toma la caja del agente, guarda el cierre que calcule cerrar y no deja entrar ventas
	// entre una cosa y la otra.
	Cerrar(ctx context.Context, agente string, cerrar func(dominio.Caja) (dominio.Cierre, error)) (dominio.Cierre, error)
}

type Caja struct {
	cajas Cajas
	ahora func() time.Time
}

func NuevaCaja(cajas Cajas, ahora func() time.Time) *Caja {
	return &Caja{cajas: cajas, ahora: ahora}
}

func (c *Caja) Lugares(ctx context.Context) ([]dominio.Lugar, error) { return c.cajas.Lugares(ctx) }

func (c *Caja) Abierta(ctx context.Context, agente string) (dominio.Caja, error) {
	return c.cajas.Abierta(ctx, agente)
}

func (c *Caja) Abrir(ctx context.Context, agente string, terminalID, inicialCentimos int64) (dominio.Caja, error) {
	if !dominio.MontoValido(inicialCentimos) {
		return dominio.Caja{}, dominio.ErrMontoInvalido
	}
	if err := c.cajas.Abrir(ctx, agente, terminalID, inicialCentimos, c.ahora()); err != nil {
		return dominio.Caja{}, err
	}
	return c.cajas.Abierta(ctx, agente)
}

func (c *Caja) Cerrar(ctx context.Context, agente string, contado map[dominio.Medio]int64) (dominio.Cierre, error) {
	return c.cajas.Cerrar(ctx, agente, func(caja dominio.Caja) (dominio.Cierre, error) {
		return caja.Cerrar(contado, c.ahora())
	})
}
