package aplicacion

import (
	"context"
	"fmt"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Ventas interface {
	// CompraHecha falla con dominio.ErrCompraNoEncontrada si no hay una venta con ese código y esa
	// huella del documento de quien compró.
	CompraHecha(ctx context.Context, codigo string, huellaDocumento []byte) (dominio.CompraHecha, error)
}

// Consultas atiende a quien compró sin cuenta y vuelve a buscar su compra.
type Consultas struct {
	ventas  Ventas
	huellas Huellas
}

func NuevasConsultas(ventas Ventas, huellas Huellas) *Consultas {
	return &Consultas{ventas: ventas, huellas: huellas}
}

func (c *Consultas) BuscarCompra(ctx context.Context, consulta dominio.Consulta) (dominio.CompraHecha, error) {
	consulta = consulta.Normalizada()
	if !consulta.Valida() {
		return dominio.CompraHecha{}, dominio.ErrCompraNoEncontrada
	}
	huella, err := huellaDeDocumento(ctx, c.huellas, consulta.TipoDocumento, consulta.NumeroDocumento)
	if err != nil {
		return dominio.CompraHecha{}, fmt.Errorf("calcular la huella del documento: %w", err)
	}
	return c.ventas.CompraHecha(ctx, consulta.Codigo, huella)
}
