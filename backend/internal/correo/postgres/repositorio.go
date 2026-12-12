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

// DatosDeAnulacion lee la venta anulada con su viaje y su nota de crédito. La hora es la que el bus pasa
// por donde sube el pasajero. El efectivo se devuelve en la terminal de la caja de donde salió, y lo
// demás en la que vendió.
func (r *Repositorio) DatosDeAnulacion(ctx context.Context, ventaID string) (aplicacion.DatosDeAnulacion, error) {
	var datos aplicacion.DatosDeAnulacion
	anulada, nota := &datos.Anulacion, &datos.Nota
	err := r.pool.QueryRow(ctx, `SELECT v.contacto, v.codigo, o.ciudad, d.ciudad,
			s.sale_en + make_interval(mins => (
				SELECT sum(p.minutos_desde_anterior) FROM paradas p WHERE p.ruta_id = s.ruta_id AND p.orden <= v.origen)::int),
			ARRAY(SELECT asiento FROM asientos_anulados WHERE venta_id = v.id ORDER BY 1)::int[],
			v.total_centimos::bigint, p.medio, p.estado = 'devuelto', COALESCE(t.nombre, ''),
			COALESCE(n.tipo, ''), COALESCE(n.serie || '-' || n.numero, ''), COALESCE(n.pdf, ''), COALESCE(n.estado = 'emitido', false)
		FROM anulaciones a
		JOIN ventas v ON v.id = a.venta_id
		JOIN pagos p ON p.id = v.pago_id
		JOIN salidas s ON s.id = v.salida_id
		JOIN paradas po ON po.ruta_id = s.ruta_id AND po.orden = v.origen
		JOIN terminales o ON o.id = po.terminal_id
		JOIN paradas pd ON pd.ruta_id = s.ruta_id AND pd.orden = v.destino
		JOIN terminales d ON d.id = pd.terminal_id
		LEFT JOIN devoluciones_en_caja dc ON dc.venta_id = v.id
		LEFT JOIN cajas c ON c.id = COALESCE(dc.caja_id, v.caja_id)
		LEFT JOIN terminales t ON t.id = c.terminal_id
		LEFT JOIN comprobantes n ON n.venta_id = v.id AND n.tipo = 'nota_credito'
		WHERE v.id::text = $1`, ventaID).Scan(&datos.Contacto, &anulada.Codigo, &anulada.Origen, &anulada.Destino, &anulada.Sale, &anulada.Asientos,
		&anulada.MontoCentimos, &anulada.Medio, &anulada.Devuelto, &anulada.Terminal, &nota.Tipo, &nota.Codigo, &nota.PDF, &nota.Emitido)
	if errors.Is(err, pgx.ErrNoRows) {
		return aplicacion.DatosDeAnulacion{}, aplicacion.ErrVentaNoExiste
	}
	if err != nil {
		return aplicacion.DatosDeAnulacion{}, fmt.Errorf("leer los datos de la anulación de la venta %s: %w", ventaID, err)
	}
	return datos, nil
}

// tablaDe separa los avisos, así anotar uno no impide mandar el otro.
func tablaDe(aviso aplicacion.Aviso) string {
	if aviso == aplicacion.AvisoDeAnulacion {
		return "correos_de_anulacion"
	}
	return "correos_de_venta"
}

// Reservar anota el aviso en una sola sentencia: si dos invocaciones llegan a la vez, la clave
// primaria deja pasar a una.
func (r *Repositorio) Reservar(ctx context.Context, aviso aplicacion.Aviso, ventaID string, ahora time.Time) (bool, error) {
	resultado, err := r.pool.Exec(ctx, "INSERT INTO "+tablaDe(aviso)+" (venta_id, enviado_en) VALUES ($1, $2) ON CONFLICT (venta_id) DO NOTHING", ventaID, ahora)
	if err != nil {
		return false, fmt.Errorf("anotar el correo de la venta %s: %w", ventaID, err)
	}
	return resultado.RowsAffected() == 1, nil
}

func (r *Repositorio) Soltar(ctx context.Context, aviso aplicacion.Aviso, ventaID string) error {
	if _, err := r.pool.Exec(ctx, "DELETE FROM "+tablaDe(aviso)+" WHERE venta_id = $1", ventaID); err != nil {
		return fmt.Errorf("soltar el correo de la venta %s: %w", ventaID, err)
	}
	return nil
}
