package aplicacion

import (
	"context"
	"errors"
	"fmt"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Ventas interface {
	// CompraHecha falla con dominio.ErrCompraNoEncontrada si no hay una venta con ese código y esa
	// huella del documento de quien compró.
	CompraHecha(ctx context.Context, codigo string, huellaDocumento []byte) (dominio.CompraHecha, error)
}

// Intentos cuenta las búsquedas fallidas de cada conexión.
type Intentos interface {
	Bloqueada(ctx context.Context, conexion string) (bool, error)
	// SumarFallo bloquea la conexión cuando llega a dominio.MaximoIntentosFallidos.
	SumarFallo(ctx context.Context, conexion string) error
}

// Consultas atiende a quien compró sin cuenta y vuelve a buscar su compra. Cada búsqueda que no
// encuentra nada cuenta como un fallo de su conexión.
type Consultas struct {
	ventas   Ventas
	huellas  Huellas
	intentos Intentos
}

func NuevasConsultas(ventas Ventas, huellas Huellas, intentos Intentos) *Consultas {
	return &Consultas{ventas: ventas, huellas: huellas, intentos: intentos}
}

func (c *Consultas) BuscarCompra(ctx context.Context, conexion string, consulta dominio.Consulta) (dominio.CompraHecha, error) {
	var compra dominio.CompraHecha
	err := c.intentar(ctx, conexion, consulta, func(codigo string, huella []byte) error {
		var err error
		compra, err = c.ventas.CompraHecha(ctx, codigo, huella)
		return err
	})
	return compra, err
}

// intentar busca con el código y la huella del documento, salvo que la conexión esté bloqueada. Una
// consulta mal escrita también es un fallo, pero no llega a KMS ni a la base.
func (c *Consultas) intentar(ctx context.Context, conexion string, consulta dominio.Consulta, buscar func(codigo string, huella []byte) error) error {
	bloqueada, err := c.intentos.Bloqueada(ctx, conexion)
	if err != nil {
		return fmt.Errorf("leer los intentos de la conexión: %w", err)
	}
	if bloqueada {
		return dominio.ErrDemasiadosIntentos
	}
	err = c.buscarCon(ctx, consulta, buscar)
	if errors.Is(err, dominio.ErrCompraNoEncontrada) {
		if errFallo := c.intentos.SumarFallo(ctx, conexion); errFallo != nil {
			return fmt.Errorf("contar el fallo de la conexión: %w", errFallo)
		}
	}
	return err
}

func (c *Consultas) buscarCon(ctx context.Context, consulta dominio.Consulta, buscar func(codigo string, huella []byte) error) error {
	consulta = consulta.Normalizada()
	if !consulta.Valida() {
		return dominio.ErrCompraNoEncontrada
	}
	huella, err := huellaDeDocumento(ctx, c.huellas, consulta.TipoDocumento, consulta.NumeroDocumento)
	if err != nil {
		return fmt.Errorf("calcular la huella del documento: %w", err)
	}
	return buscar(consulta.Codigo, huella)
}
