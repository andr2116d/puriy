// Package postgres guarda en PostgreSQL qué ventas recibieron su correo y lee lo que el correo
// necesita de cada una.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/correo/aplicacion"
)

type Repositorio struct {
	pool *pgxpool.Pool
}

func NuevoRepositorio(pool *pgxpool.Pool) *Repositorio {
	return &Repositorio{pool: pool}
}

// Datos lee el contacto cifrado y la boleta o factura de la venta; la nota de crédito no va en el
// correo de la compra. El id se compara como texto, así uno que no es uuid da «no existe».
func (r *Repositorio) Datos(ctx context.Context, ventaID string) (aplicacion.DatosDeVenta, error) {
	var (
		datos  aplicacion.DatosDeVenta
		tipo   *string
		codigo *string
		pdf    *string
		estado *string
	)
	err := r.pool.QueryRow(ctx, `SELECT v.contacto, c.tipo, c.serie || '-' || c.numero, c.pdf, c.estado
		FROM ventas v
		LEFT JOIN comprobantes c ON c.venta_id = v.id AND c.tipo <> 'nota_credito'
		WHERE v.id::text = $1`, ventaID).Scan(&datos.Contacto, &tipo, &codigo, &pdf, &estado)
	if errors.Is(err, pgx.ErrNoRows) {
		return aplicacion.DatosDeVenta{}, aplicacion.ErrVentaNoExiste
	}
	if err != nil {
		return aplicacion.DatosDeVenta{}, fmt.Errorf("leer los datos del correo de la venta %s: %w", ventaID, err)
	}
	if estado != nil && *estado == "emitido" {
		datos.Comprobante = aplicacion.ComprobanteDeVenta{Tipo: *tipo, Codigo: *codigo, PDF: *pdf, Emitido: true}
	}
	return datos, nil
}

// Reservar anota la venta en una sola sentencia: si dos invocaciones llegan a la vez, la clave
// primaria deja pasar a una.
func (r *Repositorio) Reservar(ctx context.Context, ventaID string, ahora time.Time) (bool, error) {
	resultado, err := r.pool.Exec(ctx, `INSERT INTO correos_de_venta (venta_id, enviado_en) VALUES ($1, $2)
		ON CONFLICT (venta_id) DO NOTHING`, ventaID, ahora)
	if err != nil {
		return false, fmt.Errorf("anotar el correo de la venta %s: %w", ventaID, err)
	}
	return resultado.RowsAffected() == 1, nil
}

func (r *Repositorio) Soltar(ctx context.Context, ventaID string) error {
	if _, err := r.pool.Exec(ctx, "DELETE FROM correos_de_venta WHERE venta_id = $1", ventaID); err != nil {
		return fmt.Errorf("soltar el correo de la venta %s: %w", ventaID, err)
	}
	return nil
}
