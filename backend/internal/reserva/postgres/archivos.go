package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// archivoDeVenta lee de una venta la ruta del boleto del asiento, si el asiento sigue vendido, y la
// del PDF de su comprobante ya emitido. Quién puede leerla lo pone cada consulta.
const archivoDeVenta = `
SELECT
	(SELECT b.clave FROM boletos b WHERE b.venta_id = v.id AND b.asiento = $3),
	EXISTS (SELECT 1 FROM asientos_vendidos av WHERE av.venta_id = v.id AND av.asiento = $3),
	(SELECT c.pdf FROM comprobantes c WHERE c.venta_id = v.id AND c.tipo <> 'nota_credito' AND c.estado = 'emitido')
FROM ventas v
WHERE v.codigo = $1 AND `

// ArchivoDeCuenta responde igual con una venta de otra cuenta que con una que no existe.
func (r *Repositorio) ArchivoDeCuenta(ctx context.Context, titular, codigo string, descarga dominio.Descarga) (string, error) {
	return r.archivo(ctx, archivoDeVenta+`v.titular = $2`, codigo, titular, descarga, dominio.ErrArchivoNoExiste)
}

func (r *Repositorio) ArchivoDeCompra(ctx context.Context, codigo string, huellaDocumento []byte, descarga dominio.Descarga) (string, error) {
	return r.archivo(ctx, archivoDeVenta+`v.huella_documento = $2`, codigo, huellaDocumento, descarga, dominio.ErrCompraNoEncontrada)
}

func (r *Repositorio) archivo(ctx context.Context, consulta, codigo string, quien any, descarga dominio.Descarga, sinVenta error) (string, error) {
	var (
		boleto, comprobante *string
		vendido             bool
	)
	err := r.pool.QueryRow(ctx, consulta, codigo, quien, descarga.Asiento).Scan(&boleto, &vendido, &comprobante)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", sinVenta
	}
	if err != nil {
		return "", fmt.Errorf("leer el archivo de la venta %s: %w", codigo, err)
	}
	switch {
	case descarga.Archivo == dominio.ArchivoComprobante && comprobante != nil:
		return *comprobante, nil
	case descarga.Archivo == dominio.ArchivoComprobante:
		return "", dominio.ErrArchivoEnPreparacion
	case descarga.Archivo == dominio.ArchivoBoleto && !vendido:
		// Un asiento que no es de la venta, o que se anuló, ya no tiene un boleto que sirva.
		return "", dominio.ErrArchivoNoExiste
	case descarga.Archivo == dominio.ArchivoBoleto && boleto != nil:
		return *boleto, nil
	case descarga.Archivo == dominio.ArchivoBoleto:
		return "", dominio.ErrArchivoEnPreparacion
	default:
		return "", dominio.ErrArchivoNoExiste
	}
}
